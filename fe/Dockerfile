# Tahap Build
FROM node:20.11-alpine AS builder

# Set direktori kerja
WORKDIR /app

# Salin package.json dan package-lock.json (atau yarn.lock)
COPY package.json bun.lock ./

# Install dependensi
RUN npm install

# Salin sisa kode
COPY . .

# Build aplikasi Next.js
# 'NEXT_TELEMETRY_DISABLED=1' untuk menonaktifkan telemetri
RUN NEXT_TELEMETRY_DISABLED=1 npm run build

# Tahap Produksi
FROM node:20.11-alpine AS runner

WORKDIR /app

# Hanya perlu dependensi produksi dan file build
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/public ./public
COPY --from=builder /app/package.json ./package.json

# Next.js akan diekspos di port 3000
EXPOSE 3000

# Server Next.js akan berjalan dalam mode standalone (output: "standalone")
ENV NODE_ENV production

# Perintah untuk menjalankan aplikasi
CMD ["npm", "start"]