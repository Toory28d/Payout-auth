FROM python:3.12-slim

WORKDIR /app

# requirements без расширения .txt — pip это не мешает
COPY requirements ./requirements
RUN pip install --no-cache-dir -r requirements

COPY . .

EXPOSE 8000

CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
