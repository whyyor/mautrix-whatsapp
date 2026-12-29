#!/bin/sh
# Puts patches/ on top of an upstream release in src/. The same input gives the same commit hash every time.
set -eu
tag=$1
git clone -q --branch "$tag" "${UPSTREAM:-https://github.com/mautrix/whatsapp}" src
cd src
git config user.name whyyor
git config user.email 64630224+whyyor@users.noreply.github.com
git am -3 --committer-date-is-author-date ../patches/*.patch
[ "$(git rev-list --count "$tag..HEAD")" = "$(ls ../patches/*.patch | wc -l | tr -d ' ')" ] || { echo "a patch changed nothing: already upstream?"; exit 1; }
