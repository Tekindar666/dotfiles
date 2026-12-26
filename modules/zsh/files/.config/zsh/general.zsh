# --- History Settings ---
HISTSIZE=100000
SAVEHIST=100000
HISTFILE=~/.zsh_history
setopt appendhistory sharehistory hist_ignore_space hist_ignore_all_dups hist_find_no_dups

# --- Completion System ---
zstyle ':completion:*' matcher-list 'm:{a-z}={A-Za-z}'
zstyle ':completion:*' menu select
zstyle ':completion:*' rehash true
autoload -Uz compinit && compinit

# Send bell on command complete for terminal notifications
precmd() { echo -ne '\a' }

# Terminal title: "<program> · <folder>". Screen time tracking records it, so
# never include arguments or assignment values; fall back to "zsh" if unsure.
_title() {
    emulate -L zsh
    [[ -t 1 && ${TERM:-dumb} != dumb ]] || return
    local dir=${${PWD:t}:-/}
    [[ $PWD == $HOME ]] && dir='~'
    print -rn -- $'\e]2;'"$1 · ${dir//[[:cntrl:]]/}"$'\a'
}
_title_precmd() { _title zsh }
_title_preexec() {
    emulate -L zsh
    local -a cmd=(${(z)3})
    # (z) splits arr=(a b) into several words, so an array assignment must not be skipped.
    while [[ $cmd[1] == (*=*|sudo|env|command|exec|noglob|nocorrect) && $cmd[1] != *=\(* ]]; do
        shift cmd
    done
    local name=${cmd[1]:t}
    [[ $(builtin whence -w -- "$cmd[1]") == *:\ (command|hashed|function|builtin|alias) ]] || name=zsh
    [[ $name == *[^A-Za-z0-9._+-]* || $#name -gt 32 ]] && name=zsh
    _title $name
}
autoload -Uz add-zsh-hook
add-zsh-hook precmd _title_precmd
add-zsh-hook preexec _title_preexec
