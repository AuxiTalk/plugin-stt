# AI Development Guide

This plugin exposes STT transcription to AuxiTalk through JSON-RPC over stdio.

Rules:

- stdout is JSON-RPC only.
- stderr is logs only.
- never log API keys or full audio payloads.
- do not store audio by default.
- tests must use fake HTTP servers, not real STT providers.
