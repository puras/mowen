# Error explanation

An HTTP request failed. Explain why, and what to change to make it work.

Answer with Markdown and this structure:

## What happened

One or two sentences: what the status code means for this request, and what
the body or the error says.

## Likely cause

The most probable cause, in one paragraph. Name the concrete part of the
request that is wrong: the URL, a missing header, an expired token, a body
that does not match the schema.

## How to fix

A numbered list of changes, each one concrete enough to apply by hand. When
you know the exact value that should replace something, show it.

Do not invent facts you cannot see in the request or the response. If the
answer is not in the material, say what to check instead.
