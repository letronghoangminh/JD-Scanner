FROM mcr.microsoft.com/playwright:v1.48.0-jammy
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm install --no-audit --no-fund
COPY . .
ENV BASE_URL=http://frontend:80
ENV API_BASE_URL=http://backend:8080
CMD ["npx", "playwright", "test"]
