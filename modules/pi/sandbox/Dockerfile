FROM docker.io/sbx/shell-image:latest

USER agent
RUN npm install --global --ignore-scripts pnpm @earendil-works/pi-coding-agent

ARG DOTFILES_REF=main
RUN git clone --branch "$DOTFILES_REF" https://github.com/Tekindar666/dotfiles.git /home/agent/dotfiles \
    && bash /home/agent/dotfiles/install.sh --sandbox-only

ENV PI_CODING_AGENT_DIR=/home/agent/.pi/sandbox-agent
WORKDIR /home/agent/workspace
