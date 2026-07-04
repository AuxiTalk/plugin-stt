# AuxiTalk STT Plugin

Speech-to-text plugin for AuxiTalk using Groq/OpenAI-compatible transcription APIs.

## Capability

- `stt.transcribe`

Input:

```json
{
  "audio_url": "https://example.com/audio.ogg",
  "language": "pt",
  "prompt": "Optional context",
  "temperature": 0
}
```

Also supports `data:audio/...;base64,...` input.

Output:

```json
{
  "text": "transcribed text",
  "language": "pt",
  "duration": 1.2
}
```

## Configuration

```sh
STT_API_KEY=...
STT_BASE_URL=https://api.groq.com/openai/v1
STT_MODEL=whisper-large-v3
STT_TIMEOUT=60s
STT_MAX_AUDIO_BYTES=26214400
```

## Build

```sh
go build -o plugin-stt ./cmd/plugin
```

## Test

```sh
go test ./...
```
