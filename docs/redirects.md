---
title: Redirect behavior
description: Choose a redirect status or configure an HTML wait page with a message and fallback link.
sidebar_position: 4
---

## HTTP redirect

A public request returns the selected status and a `Location` header. The default is 302.

| Status | Meaning |
| --- | --- |
| 301 | Permanent move. |
| 302 | Temporary destination. |
| 303 | See a separate result page. |
| 307 | Temporary redirect with method preservation. |
| 308 | Permanent redirect with method preservation. |

The service accepts GET and HEAD on public links. It sends `Cache-Control: no-store` on public responses so clients can pick up updates. Use 302 when you expect to edit a destination.

## HTML redirect

Set `mode` to `html` and `delaySeconds` to an integer from 0 to 3600. The service sends a 200 HTML page with a timed browser refresh. Zero asks the browser to proceed immediately. The page has a **click here** link even when automatic refresh does not run.

Set `message` to show plain text above that link. It can contain newlines and takes at most 2000 UTF-8 bytes.

```json
{
  "redirect": {
    "mode": "html",
    "delaySeconds": 4,
    "message": "The project has moved. Opening its new home."
  }
}
```

To switch back to an immediate redirect, patch the link with `{"redirect":{"mode":"http","statusCode":302}}`. The delay and message are cleared.
