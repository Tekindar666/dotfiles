source "$HOME/.config/zsh/platform/macos.zsh"
source "$HOME/.config/zsh/shared.zsh"

alias nx='pnpm nx'
alias sand='nx start sandbox'
alias se='nx setup environment'
alias sv='nx setup:vault environment'
export NX_TUI=false

export PATH="$HOME/.local/bin:$PATH"
export PATH="$HOME/.cargo/bin:$PATH"
