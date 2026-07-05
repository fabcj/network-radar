# frontend/Dockerfile
FROM denoland/deno:debian

WORKDIR /app

COPY . .

EXPOSE 5173

CMD ["deno", "run", "-A", "npm:vite", "--host"]