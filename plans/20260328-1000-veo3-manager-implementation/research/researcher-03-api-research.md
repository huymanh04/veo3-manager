# Google Labs Veo/Flow API Research
**Date:** 2026-03-28 | **Focus:** Internal API Endpoints & Authentication

## Executive Summary
Research reveals **limited public documentation** of Google Labs' internal API. Most endpoints are proprietary; Google provides Vertex AI as public API. Key findings indicate specific domains/patterns but implementation details remain undocumented.

## Key Findings

### 1. Primary API Domains Identified
- **labs.google.com** — Main frontend; handles project config, media management, auth
- **aisandbox-pa.googleapis.com** — AI sandbox inference endpoint (Veo, Flow, Whisk)
- **lh3.googleusercontent.com** — CDN for media assets
- Network analysis shows labs.google dominates request volume

### 2. Known Endpoints (Partial)
From network traffic analysis:
- **POST /images** — Image generation (requires reCAPTCHA solving)
- **POST /videos** — Video generation (requires reCAPTCHA solving)
- **POST /videos/gif** — GIF creation (no reCAPTCHA)
- **POST /videos/concatenate** — Video concatenation (no reCAPTCHA)

### 3. Authentication Mechanism
- **Session-based:** Chrome extension "Google Labs & Sora Token Extractor" captures auth tokens automatically
- **Token Storage:** Local browser storage only; auto-detects on labs.google domain
- **OAuth 2.0 Context:** Labs uses OAuth but specific token structure undocumented
- **reCAPTCHA:** V3 integration required for image/video generation endpoints

### 4. Request/Response Format
- **Protocol:** HTTP/3 (benefits: reduced latency, request multiplexing)
- **Content-Type:** application/json (assumed standard)
- **Latency Profile:**
  - Prompt submission: 200ms-1.5s average
  - Configuration calls: 200ms-1.5s average
  - Video generation: Much higher due to computational overhead
- **Response Format:** JSON with status info and result sets (exact schema unknown)

### 5. Polling & Status Tracking
- **Polling Method:** Undocumented; likely polling GET endpoint with generation ID
- **Generation IDs:** Tracked per request but tracking mechanism unclear
- **Status Updates:** Real-time updates suggested by UI behavior
- **Result Management:** Generations appear as tiles; flexible sorting possible

### 6. Video Download/Media URLs
- **CDN:** lh3.googleusercontent.com serves generated assets
- **URL Format:** Unknown; likely OAuth-validated redirect
- **Persistence:** Media expires after period (duration unknown)
- **Direct Access:** Likely requires valid session tokens

## Notable Constraints
- **No Official API Documentation:** Google Labs intentionally doesn't publish endpoint specs
- **reCAPTCHA Requirement:** Adds complexity to automation; V3 tokens needed
- **Rate Limiting:** Per-minute generation limits after high daily usage
- **Rate Limit Headers:** Returned in responses but exact format undocumented

## Architecture Observations
- **Microservice Pattern:** Separate domains for auth, inference, media delivery
- **Latency Strategy:** HTTP/3 suggests optimization for real-time operations
- **Sandbox Isolation:** aisandbox-pa.googleapis.com isolates experimental features

## Critical Gaps
1. Exact request/response JSON schemas for /videos endpoint
2. Generation ID format and lifecycle
3. reCAPTCHA V3 token submission format
4. Polling interval recommendations
5. Token refresh/expiration handling
6. Rate limit header specifications
7. Media URL signing/validation mechanism

## Recommendations
- **Network Capture:** Use browser DevTools Network tab while authenticated to capture live requests
- **Token Extraction:** Deploy Google Labs & Sora Token Extractor for auth tokens
- **Reverse Engineering:** Analyze HAR files from legitimate Flow usage sessions
- **Caution:** Respect Google's ToS; undocumented APIs subject to breaking changes

## Sources Consulted
- Keysight network traffic analysis (Flow AI with Veo3)
- Google Labs official documentation
- Chrome Web Store (token extractor tool)
- Google Cloud/Vertex AI public API docs
- Developer forum discussions

---
**Status:** Research Complete | **Confidence:** Medium (public info limited) | **Implementation Ready:** No (gaps exist)
