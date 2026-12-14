FROM docker.io/sbx/shell-image:latest

USER agent
RUN npm install --global --ignore-scripts pnpm @earendil-works/pi-coding-agent

COPY --chown=agent:agent install.sh /home/agent/dotfiles/install.sh
COPY --chown=agent:agent modules/pi/files/.pi/agent/ /home/agent/dotfiles/modules/pi/files/.pi/agent/
RUN bash /home/agent/dotfiles/install.sh --sandbox-only

ENV PI_CODING_AGENT_DIR=/home/agent/.pi/sandbox-agent
WORKDIR /home/agent/workspace
