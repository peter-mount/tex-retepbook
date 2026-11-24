# This Dockerfile will create a docker image based on the official TexLive image
# and then include this document class so it's ready for building documents
# in a consistent manner.
#
# This uses the gitlab image but the docker hub image is listed
ARG BASE_IMAGE=registry.gitlab.com/islandoftex/images/texlive:latest
#ARG BASE_IMAGE=texlive/texlive:latest
FROM ${BASE_IMAGE} AS base

FROM base AS addons

ENV LANG=C.UTF-8
ENV LC_ALL=C.UTF-8
ENV DEBIAN_FRONTEND=noninteractive

# Install missing system fonts else LuaLatex complains
RUN apt-get update &&\
    apt-get install -y \
        fonts-liberation fonts-liberation2 \
        fonts-dejavu-core fonts-noto-core \
        fonts-katex &&\
        rm -rf /var/lib/apt/lists/* && \
    apt-get clean &&\
    rm -rf /var/lib/apt/lists/* &&\
    fc-cache -fv

# Ensure we also have extra fonts in TexLocal and update lua's cache
RUN tlmgr install collection-fontsrecommended collection-fontsextra &&\
    luaotfload-tool -u -f

# Now install the class
COPY src/ /usr/local/texlive/texmf-local/tex/latex/retep
RUN mktexlsr
