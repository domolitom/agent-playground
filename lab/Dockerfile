FROM alpine:3.23
RUN apk add --no-cache curl
COPY agent /agent
WORKDIR /root
CMD ["/agent"]
