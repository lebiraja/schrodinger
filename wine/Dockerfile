# Build image for Schrodinger's Wine. Debian 12 keeps the requirement at glibc 2.36.
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
      gcc g++ make flex bison pkg-config gettext xz-utils patch file ca-certificates \
      gcc-mingw-w64-x86-64 gcc-mingw-w64-i686 g++-mingw-w64-x86-64 g++-mingw-w64-i686 \
      libx11-dev libxext-dev libxrandr-dev libxi-dev libxcursor-dev libxfixes-dev \
      libxrender-dev libxcomposite-dev libxinerama-dev libxxf86vm-dev libfreetype-dev \
      libfontconfig-dev libgnutls28-dev libegl-dev libgl-dev libvulkan-dev libdbus-1-dev \
      libasound2-dev libpulse-dev libudev-dev libwayland-dev libxkbcommon-dev \
      libxkbregistry-dev libunwind-dev libkrb5-dev \
      xvfb xauth fonts-liberation \
    && rm -rf /var/lib/apt/lists/*
