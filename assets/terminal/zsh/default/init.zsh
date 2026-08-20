# OneClickConfiguration managed Zsh profile.

if ! command -v brew >/dev/null 2>&1; then
  if [[ -x /opt/homebrew/bin/brew ]]; then
    eval "$(/opt/homebrew/bin/brew shellenv)"
  elif [[ -x /usr/local/bin/brew ]]; then
    eval "$(/usr/local/bin/brew shellenv)"
  fi
fi

export PATH="$HOME/.local/bin:$PATH"
export EDITOR="${EDITOR:-vim}"
export VISUAL="${VISUAL:-$EDITOR}"

HISTFILE="${XDG_STATE_HOME:-$HOME/.local/state}/zsh/history"
HISTSIZE=50000
SAVEHIST=10000
mkdir -p "${HISTFILE:h}"
setopt append_history share_history hist_ignore_all_dups hist_reduce_blanks
setopt autocd interactive_comments

autoload -Uz compinit
_oneclick_zcompdump="${XDG_CACHE_HOME:-$HOME/.cache}/zsh/zcompdump"
mkdir -p "${_oneclick_zcompdump:h}"
compinit -d "$_oneclick_zcompdump"
unset _oneclick_zcompdump

if command -v brew >/dev/null 2>&1; then
  _oneclick_brew_prefix="$(brew --prefix)"
  fpath=("$_oneclick_brew_prefix/share/zsh/site-functions" $fpath)
  [[ -r "$_oneclick_brew_prefix/share/zsh-autosuggestions/zsh-autosuggestions.zsh" ]] && source "$_oneclick_brew_prefix/share/zsh-autosuggestions/zsh-autosuggestions.zsh"
  [[ -r "$_oneclick_brew_prefix/share/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh" ]] && source "$_oneclick_brew_prefix/share/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh"
  unset _oneclick_brew_prefix
else
  for _oneclick_plugin in \
    /usr/share/zsh-autosuggestions/zsh-autosuggestions.zsh \
    /usr/share/zsh/plugins/zsh-autosuggestions/zsh-autosuggestions.zsh; do
    [[ -r "$_oneclick_plugin" ]] && source "$_oneclick_plugin" && break
  done
  for _oneclick_plugin in \
    /usr/share/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh \
    /usr/share/zsh/plugins/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh; do
    [[ -r "$_oneclick_plugin" ]] && source "$_oneclick_plugin" && break
  done
  unset _oneclick_plugin
fi

alias ll='ls -lah'
alias gs='git status --short --branch'

if command -v starship >/dev/null 2>&1; then
  eval "$(starship init zsh)"
fi
