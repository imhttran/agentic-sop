#!/usr/bin/env sh
# Install (or remove) the SOP agent skills for every coding agent that supports them.
#
# A skill is a folder containing a SKILL.md. Both Zed and Claude Code discover skills
# as direct children of a skills root and expose each one as a slash command named
# after its folder:
#
#   zed     global  ~/.agents/skills/<name>/SKILL.md          every project
#           project <project>/.agents/skills/<name>/SKILL.md   that project only
#   claude  global  ~/.claude/skills/<name>/SKILL.md          every project
#           project <project>/.claude/skills/<name>/SKILL.md   that project only
#
# The platforms share one canonical skill tree (this checkout's skills/), so this
# script links the same folders into whichever roots you ask for. The checkout stays
# the single source of truth and the installed skills stay live against it.
#
# A fresh install gets the core set (11 commands). --full installs every shipped
# command (24); --rag adds the four RAG skills; --with adds one of the four
# individually installable commands. An existing SOP-owned install is preserved on
# upgrade unless --core or --full selects a new set explicitly.
#
# It is idempotent, changes only verified SOP-owned entries, needs no root privileges,
# and never clobbers an entry it does not own.
#
# Usage:
#   scripts/install/install-skills.sh [TARGET] [--global | --project [DIR]]
#                                     [--core | --full] [--rag] [--with NAME]
#                                     [--uninstall] [--dry-run] [--force]
#
#   TARGET          zed | claude | all   (default: all)
#   --global        install into the target's user-scope skills root (the default)
#   --project [DIR] install into DIR's project-scope skills root (DIR defaults to
#                   the current directory)
#   --core          install exactly the 11 core commands (also switches an existing
#                   full install to core)
#   --full          install every shipped command, including the capability aliases
#   --rag           add the four RAG skills to the selected set
#   --with NAME     add one optional skill: decision-ab, mcp-live-validation,
#                   sop-browser-test, or sop-security-scan
#   --uninstall     remove every SOP-owned skill entry from the scope
#   --dry-run       print what would happen, change nothing
#   --force         replace a SOP-named symlink that points somewhere else
#
# With `all` in the user scope, a target whose agent directory is absent is skipped;
# name the target explicitly to install it anyway. Thin wrappers live beside this
# script: scripts/install/install-zed-skills.sh and
# scripts/install/install-claude-skills.sh.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# This script lives at scripts/install/install-skills.sh, so the repository root is two
# levels up.
repo_dir=$(CDPATH= cd -- "$script_dir/../.." && pwd)
source_dir="$repo_dir/skills"
catalog="$script_dir/skill-catalog.txt"

if [ ! -f "$catalog" ]; then
  echo "install-skills: the installer catalog is missing: $catalog" >&2
  exit 1
fi

# names_in_tier prints, one per line, the skills in one catalog tier.
names_in_tier() {
  tier=$1
  while read -r t n; do
    case "$t" in
      '' | \#*) continue ;;
    esac
    if [ "$t" = "$tier" ]; then
      printf '%s\n' "$n"
    fi
  done <"$catalog"
  return 0
}

# word_in reports whether needle is one of the whitespace-separated words in haystack.
word_in() {
  needle=$1
  haystack=$2
  for word in $haystack; do
    if [ "$word" = "$needle" ]; then
      return 0
    fi
  done
  return 1
}

# Validate the catalog once, before any argument can act on it.
while read -r tier name; do
  case "$tier" in
    '' | \#*) continue ;;
  esac
  case "$tier" in
    core | alias | rag | optional) ;;
    *)
      echo "install-skills: unknown tier '$tier' in $catalog" >&2
      exit 1
      ;;
  esac
  if [ -z "$name" ] || [ ! -f "$source_dir/$name/SKILL.md" ]; then
    echo "install-skills: catalog names a missing skill: $name" >&2
    exit 1
  fi
done <"$catalog"

core_skills=$(names_in_tier core)
alias_skills=$(names_in_tier alias)
rag_skills=$(names_in_tier rag)
optional_skills=$(names_in_tier optional)
all_skills="$core_skills
$alias_skills
$rag_skills
$optional_skills"

usage() {
  cat <<'EOF'
Usage: scripts/install/install-skills.sh [TARGET] [--global | --project [DIR]]
                                         [--core | --full] [--rag] [--with NAME]
                                         [--uninstall] [--dry-run] [--force]

  TARGET           zed | claude | all   (default: all)
  --global         install into the target's user-scope skills root (the default)
  --project [DIR]  install into DIR's project-scope skills root (DIR defaults to the
                   current directory)
  --core           install exactly the 11 core commands (also switches an existing
                   full install to core)
  --full           install every shipped command, including the capability aliases
  --rag            add the four RAG skills to the selected set
  --with NAME      add one optional skill: decision-ab, mcp-live-validation,
                   sop-browser-test, or sop-security-scan
  --uninstall      remove every SOP-owned skill entry from the scope
  --dry-run        print what would happen, change nothing
  --force          replace a SOP-named symlink that points somewhere else

Skill roots:
  zed     global  ~/.agents/skills      project  <dir>/.agents/skills
  claude  global  ~/.claude/skills      project  <dir>/.claude/skills

Examples:
  scripts/install/install-skills.sh zed
  scripts/install/install-skills.sh zed --full
  scripts/install/install-skills.sh zed --core
  scripts/install/install-skills.sh zed --rag
  scripts/install/install-skills.sh zed --with decision-ab
  scripts/install/install-skills.sh claude --project ~/work/api
  scripts/install/install-skills.sh all --dry-run

A fresh install gets the core set. An existing SOP-owned install is preserved on
upgrade; pass --core to switch it to the core set.
EOF
}

target=all
scope=global
project_dir=""
uninstall=0
dry_run=0
force=0
mode=""
want_rag=0
with_names=""

while [ $# -gt 0 ]; do
  case "$1" in
    zed | claude | all)
      target=$1
      shift
      ;;
    --global) scope=global; shift ;;
    --project)
      scope=project
      # An optional explicit directory follows, unless the next argument is a flag.
      if [ $# -ge 2 ] && [ "${2#--}" = "$2" ]; then
        project_dir=$2
        shift
      fi
      shift
      ;;
    --project=*) scope=project; project_dir=${1#--project=}; shift ;;
    --core)
      if [ "$mode" = full ]; then
        echo "install-skills: --core and --full are mutually exclusive" >&2
        exit 2
      fi
      mode=core
      shift
      ;;
    --full)
      if [ "$mode" = core ]; then
        echo "install-skills: --core and --full are mutually exclusive" >&2
        exit 2
      fi
      mode=full
      shift
      ;;
    --rag) want_rag=1; shift ;;
    --with | --with=*)
      if [ "$1" = --with ]; then
        [ $# -ge 2 ] || { echo "install-skills: --with requires a skill name" >&2; exit 2; }
        name=$2
        shift 2
      else
        name=${1#--with=}
        shift
      fi
      if ! word_in "$name" "$optional_skills"; then
        echo "install-skills: --with accepts one of: $(echo $optional_skills)" >&2
        exit 2
      fi
      with_names="$with_names $name"
      ;;
    --uninstall) uninstall=1; shift ;;
    --dry-run) dry_run=1; shift ;;
    --force) force=1; shift ;;
    -h | --help) usage; exit 0 ;;
    *)
      echo "install-skills: unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [ "$scope" = project ]; then
  if [ -z "$project_dir" ]; then
    project_dir=$PWD
  fi
  if [ ! -d "$project_dir" ]; then
    echo "install-skills: project directory does not exist: $project_dir" >&2
    exit 1
  fi
  project_dir=$(CDPATH= cd -- "$project_dir" && pwd)
fi

if [ "$(id -u)" = 0 ]; then
  echo "install-skills: warning: skills are per-user; root is not required" >&2
fi

# Report the fail-closed precondition: the skills drive the `sop` CLI, so it must be
# installed before they can do anything.
if command -v sop >/dev/null 2>&1; then
  :
else
  echo "install-skills: warning: 'sop' is not on PATH; the skills will fail closed" >&2
  echo "install-skills:          until it is installed (see the project README / 'make install')" >&2
fi

if [ ! -d "$source_dir" ]; then
  echo "install-skills: source skills directory is missing: $source_dir" >&2
  exit 1
fi

case "$target" in
  all) targets="zed claude" ;;
  *) targets=$target ;;
esac

# agent_dir is the per-agent directory under HOME (or the project) that holds skills.
agent_dir() {
  case "$1" in
    zed) echo ".agents" ;;
    claude) echo ".claude" ;;
  esac
}

# skills_root is the skills root for a target in the selected scope.
skills_root() {
  sub=$(agent_dir "$1")
  if [ "$scope" = project ]; then
    echo "$project_dir/$sub/skills"
  else
    echo "$HOME/$sub/skills"
  fi
}

# run performs an action, or prints it under --dry-run.
run() {
  if [ "$dry_run" -eq 1 ]; then
    echo "would: $*"
  else
    "$@"
  fi
}

# is_sop_link reports whether dest is a symlink into this checkout's skills/ tree. A
# link anywhere else is foreign and is never removed or replaced without --force.
is_sop_link() {
  dest=$1
  [ -L "$dest" ] || return 1
  link_target=$(readlink "$dest" || true)
  case "$link_target" in
    "$source_dir"/*) return 0 ;;
  esac
  return 1
}

# existing_sop_skills prints the verified SOP-owned links already in root.
existing_sop_skills() {
  root=$1
  for skill in $all_skills; do
    if is_sop_link "$root/$skill"; then
      printf '%s\n' "$skill"
    fi
  done
}

# select_skills prints the skills to install for one root. The default is the current
# core set plus any verified SOP-owned links already present, so an upgrade adds new core
# commands without shrinking a full, RAG, or optional install. --core or --full selects
# a new set explicitly; --rag and --with only ever add.
select_skills() {
  root=$1
  case "$mode" in
    core) base=$core_skills ;;
    full) base=$all_skills ;;
    *)
      # Preserve extras, but still install the current core set so a new core skill
      # reaches an existing install on upgrade.
      base="$core_skills
$(existing_sop_skills "$root")"
      ;;
  esac
  if [ "$want_rag" -eq 1 ]; then
    base="$base
$rag_skills"
  fi
  if [ -n "$with_names" ]; then
    base="$base
$with_names"
  fi
  # Emit in canonical order and drop duplicates.
  for skill in $all_skills; do
    if word_in "$skill" "$base"; then
      printf '%s\n' "$skill"
    fi
  done
}

# install_target links (or removes) the SOP skills for one target and one root.
install_target() {
  root=$1

  if [ "$uninstall" -eq 0 ]; then
    run mkdir -p "$root"
    selected=$(select_skills "$root")
  else
    selected=""
  fi

  t_changed=0
  t_skipped=0

  # An explicit --core or --full reconciles: a verified SOP-owned link that is not in
  # the selected set is removed. This is what makes switching an existing full install
  # to core an explicit operator action. Foreign symlinks and user files are untouched.
  if [ "$uninstall" -eq 0 ] && [ -n "$mode" ]; then
    for skill in $all_skills; do
      if word_in "$skill" "$selected"; then
        continue
      fi
      dest="$root/$skill"
      if is_sop_link "$dest"; then
        run rm -f "$dest"
        echo "  removed $dest"
        t_changed=$((t_changed + 1))
      fi
    done
  fi

  if [ "$uninstall" -eq 1 ]; then
    for skill in $all_skills; do
      dest="$root/$skill"
      if [ -L "$dest" ]; then
        if is_sop_link "$dest"; then
          run rm -f "$dest"
          echo "  removed $dest"
          t_changed=$((t_changed + 1))
        else
          echo "  skip: $dest is a symlink to $(readlink "$dest") (not SOP's); leaving it" >&2
          t_skipped=$((t_skipped + 1))
        fi
      elif [ -e "$dest" ]; then
        echo "  skip: $dest exists and is not a SOP symlink; leaving it" >&2
        t_skipped=$((t_skipped + 1))
      fi
    done
    changed=$((changed + t_changed))
    skipped=$((skipped + t_skipped))
    return
  fi

  for skill in $selected; do
    src="$source_dir/$skill"
    dest="$root/$skill"

    if [ ! -f "$src/SKILL.md" ]; then
      echo "install-skills: missing source skill: $src/SKILL.md" >&2
      exit 1
    fi

    if [ -L "$dest" ]; then
      link_target=$(readlink "$dest" || true)
      if [ "$link_target" = "$src" ]; then
        echo "  ok: $dest"
        continue
      fi
      if [ "$force" -eq 1 ]; then
        run rm -f "$dest"
      else
        echo "  skip: $dest is a symlink to $link_target; re-run with --force to replace it" >&2
        t_skipped=$((t_skipped + 1))
        continue
      fi
    elif [ -e "$dest" ]; then
      echo "  skip: $dest exists and is not a symlink; remove it yourself, then re-run" >&2
      t_skipped=$((t_skipped + 1))
      continue
    fi

    run ln -s "$src" "$dest"
    echo "  linked $dest -> $src"
    t_changed=$((t_changed + 1))
  done

  changed=$((changed + t_changed))
  skipped=$((skipped + t_skipped))
}

changed=0
skipped=0
processed=0

for t in $targets; do
  # In the user scope, `all` installs only the agents actually present, so it never
  # creates configuration for an agent this machine does not use.
  if [ "$target" = all ] && [ "$scope" = global ]; then
    marker="$HOME/$(agent_dir "$t")"
    if [ ! -d "$marker" ]; then
      echo "skip: $t (no $marker); install that agent, or run: install-skills.sh $t" >&2
      continue
    fi
  fi

  root=$(skills_root "$t")
  processed=$((processed + 1))

  echo "SOP skills -> $t"
  echo "  scope: $scope"
  echo "  root:  $root"
  install_target "$root"
  echo
done

if [ "$processed" -eq 0 ]; then
  echo "install-skills: no supported agent environment found (looked for: $targets)" >&2
  echo "install-skills: name one explicitly, e.g. install-skills.sh zed" >&2
  exit 1
fi

if [ "$uninstall" -eq 1 ]; then
  echo "done ($changed removed, $skipped skipped)."
else
  echo "done ($changed changed, $skipped skipped)."
  echo "  in your agent, type \"/\" in the message editor to find the SOP commands."
fi
