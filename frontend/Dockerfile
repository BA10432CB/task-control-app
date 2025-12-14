FROM node:20-alpine

WORKDIR /app

# COPY package files
COPY package*.json ./

# install dependencies
RUN nmp install

# Copy source code
COPY . .

EXPOSE 5173

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]