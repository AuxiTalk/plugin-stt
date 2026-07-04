# Usage

## Capability

`stt.transcribe` converts audio to text from any AuxiTalk input channel.

This means Telegram, WhatsApp, webhooks, local files served over HTTP, or any plugin can emit/request transcription by producing an action like:

```json
{
  "type": "stt.stt.transcribe",
  "risk": "low",
  "payload": {
    "audio_url": "{{payload.audio_url}}",
    "language": "pt"
  }
}
```

When registered in AuxiTalk Core, plugin capabilities are addressed as `<plugin-id>.<capability>`, so this plugin's action type is:

```text
stt.stt.transcribe
```

## Groq

```sh
STT_API_KEY=gsk_...
STT_BASE_URL=https://api.groq.com/openai/v1
STT_MODEL=whisper-large-v3
```

## Inputs

Supported `audio_url` values:

- `https://...` or `http://...`
- `data:audio/ogg;base64,...`
- `data:audio/wav;base64,...`

The plugin does not persist audio by default.
