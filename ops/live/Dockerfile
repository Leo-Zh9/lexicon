# Runs a project's official Linux release on a virtual display so a
# translation bug can be reproduced live and its window captured (xwd).
FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
      xvfb x11-apps x11-utils xdotool openbox dunst dbus-x11 imagemagick \
      fonts-noto-core fonts-noto-ui-core fonts-dejavu-core \
      libgl1 libegl1 libopengl0 libxkbcommon-x11-0 libxcb-cursor0 libxcb-icccm4 libxcb-image0 \
      libxcb-keysyms1 libxcb-randr0 libxcb-render-util0 libxcb-shape0 libxcb-xinerama0 libxcb-xkb1 \
      libfontconfig1 libdbus-1-3 libglib2.0-0t64 libgssapi-krb5-2 libnss3 libxcomposite1 libxdamage1 \
      libxrandr2 libxtst6 libusb-1.0-0 libpcsclite1 libxkbfile1 libasound2t64 libpulse0 ca-certificates curl locales \
    && sed -i 's/# \(km_KH\|th_TH\|fi_FI\|sk_SK\|ga_IE\|da_DK\|fa_IR\|en_US\).UTF-8/\1.UTF-8/' /etc/locale.gen; locale-gen \
    && rm -rf /var/lib/apt/lists/*
ENV LANG=en_US.UTF-8
