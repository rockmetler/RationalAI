# Gemma Local LLM Setup

Use local Gemma for eco-friendly, private intent parsing.

## Quick Start

### 1. Install Ollama

Download from [ollama.ai](https://ollama.ai)

**macOS/Linux:**
```bash
curl https://ollama.ai/install.sh | sh
```

**Windows:** Download installer from ollama.ai

### 2. Pull Gemma Model

```bash
# 7B model (recommended, ~2.5GB)
ollama pull gemma:7b

# Or 2B model (lightweight, ~1GB)
ollama pull gemma:2b
```

### 3. Start Ollama Server

```bash
ollama serve
```

Ollama runs on `http://localhost:11434` by default.

### 4. Use RationalAI with Gemma

```bash
./rational
```

The CLI will detect Ollama and use Gemma automatically.

---

## Behavior

### With Ollama Running

```
============================================================
  RationalAI - Code Generation
============================================================

  ✓ Using local Gemma (Ollama) for intent parsing
```

User types: `"REST API for task management with PostgreSQL"`

Gemma parses intent → Returns Request JSON → Continues to architecture selection.

**~500ms latency** (local inference)

### Without Ollama

```
============================================================
  RationalAI - Code Generation
============================================================

  Gemma not detected - using interactive mode
  Tip: Install Ollama (https://ollama.ai) and run 'ollama pull gemma:7b'
```

Falls back to interactive prompts (current behavior).

---

## How It Works

### Prompt Sent to Gemma

```
You are a code generation intent parser. Extract structured intent from user input.

User intent: "REST API for task management with PostgreSQL"

Respond ONLY with valid JSON (no explanation) matching this schema:
{
  "id": "req_<timestamp>",
  "intent": "what they want to build",
  "domain": "problem domain",
  "entities": [],
  "endpoints": [],
  "constraints": {
    "hard": ["must_have_requirements"],
    "soft": ["nice_to_have"]
  },
  "preferences": {
    "efficiency": 0.7,
    "readability": 0.8
  }
}
```

### Gemma Response

```json
{
  "id": "req_20240410_001",
  "intent": "REST API for task management",
  "domain": "productivity",
  "entities": [{
    "name": "Task",
    "fields": [
      {"name": "id", "type": "uuid"},
      {"name": "title", "type": "string"},
      {"name": "status", "type": "string"}
    ]
  }],
  "endpoints": [
    {"method": "GET", "path": "/tasks", "returns": "[]Task"},
    {"method": "POST", "path": "/tasks", "accepts": "Task", "returns": "Task"}
  ],
  "constraints": {
    "hard": ["PostgreSQL"],
    "soft": []
  },
  "preferences": {
    "efficiency": 0.7,
    "readability": 0.8
  }
}
```

### Validation

If Gemma's output:
- ✅ Is valid JSON
- ✅ Matches Request schema
- ✅ Passes `request.Validate()`

→ Used for architecture selection

If invalid:
- Falls back to interactive mode
- Shows error message
- User provides input manually

---

## Configuration

### Change Model

Edit `cli/app.go`:

```go
gemmaParser := engine.NewGemmaParser(&engine.GemmaConfig{
    OllamaURL: "http://localhost:11434",
    Model:     "gemma:2b",  // Change this
})
```

### Change Ollama URL

```go
gemmaParser := engine.NewGemmaParser(&engine.GemmaConfig{
    OllamaURL: "http://192.168.1.100:11434",  // Remote Ollama server
    Model:     "gemma:7b",
})
```

---

## Performance

| Metric | Value |
|--------|-------|
| **Latency** | 500ms - 2s (on GPU: 100-500ms) |
| **Memory** | 7B model: ~8GB RAM, 2B model: ~4GB RAM |
| **CPU Usage** | Varies with model, generally low with GPU |
| **Cost** | $0 (local, no API calls) |
| **Privacy** | 100% (data never leaves your machine) |

---

## Future: Prompt Optimization

The system tracks parsing feedback:

```go
// Recorded for future improvements
a.PromptOpt.RecordFeedback(userInput, req, "good")
```

**Future features (Phase 2):**
- Analyze parsing errors
- Identify ambiguous phrases
- Add clarifying examples to prompt
- Auto-improve prompt based on feedback
- Track success rate over time

```go
stats := a.PromptOpt.GetStats()
// {
//   "total": 145,
//   "good": 142,
//   "ambiguous": 2,
//   "wrong": 1,
//   "success_rate": 0.979
// }
```

---

## Troubleshooting

### "Failed to connect to Ollama"
- Is `ollama serve` running?
- Is it on localhost:11434?
- Check: `curl http://localhost:11434/api/tags`

### "JSON parse error"
- Gemma output wasn't valid JSON
- Falls back to interactive mode
- Retry with clearer wording

### Slow inference
- First run downloads model (~2.5GB)
- GPU acceleration: Check Ollama docs
- Or use smaller model: `gemma:2b`

### Out of memory
- Gemma 7B needs ~8GB RAM
- Try `gemma:2b` (smaller model)
- Or run Ollama on a machine with more RAM

---

## Alternatives (Future)

- **llama.cpp** - Lightweight, can run on CPU
- **vLLM** - Higher throughput
- **LocalAI** - Multiple model support
- **Hugging Face Inference API** - Local or cloud

For now, **Ollama is recommended** (easiest, most reliable).
