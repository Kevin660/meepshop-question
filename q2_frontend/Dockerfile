# 使用官方 Nginx 鏡像
FROM nginx:alpine

# 複製前端文件到 Nginx 目錄
COPY index.html /usr/share/nginx/html/
COPY app.js /usr/share/nginx/html/

# 複製 Nginx 配置文件
COPY nginx.conf /etc/nginx/conf.d/default.conf

# 暴露端口
EXPOSE 80
