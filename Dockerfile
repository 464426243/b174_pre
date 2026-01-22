FROM golang:1.21

# Install raylib dependencies
RUN apt-get update && apt-get install -y \
    libgl1-mesa-dev \
    libxi-dev \
    libxcursor-dev \
    libxrandr-dev \
    libxinerama-dev \
    libwayland-dev \
    libxkbcommon-dev \
    gcc \
    git \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /app

# Copy source files
COPY . .

# Default to bash shell for development
CMD ["/bin/bash"]