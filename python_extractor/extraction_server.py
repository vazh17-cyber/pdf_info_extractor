# extraction_server.py
from fastapi import FastAPI, UploadFile, File
import pymupdf4llm
import uvicorn
import shutil
import os

app = FastAPI()

@app.post("/extract")
async def extract_pdf(file: UploadFile = File(...)):
    # Save temp file
    temp_path = f"temp_{file.filename}"
    with open(temp_path, "wb") as buffer:
        shutil.copyfileobj(file.file, buffer)
    
    try:
        # Convert PDF to Markdown (Effective for LLMs and structure)
        md_text = pymupdf4llm.to_markdown(temp_path)
        return {"content": md_text, "status": "success", "file": file.filename}
    finally:
        if os.path.exists(temp_path):
            os.remove(temp_path)

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8000)