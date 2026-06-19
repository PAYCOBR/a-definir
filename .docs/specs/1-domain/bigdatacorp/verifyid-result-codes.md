# VERIFYID Result Codes — reference table (FACT)

Documentoscopy/biometrics (VERIFYID family) result codes, as documented by
BigDataCorp. This is reference FACT, not design. The decision machine that
consumes it lives in 1-domain/rules.md (ADR 0009).

The "Expected" column maps each code to one of four buckets:
- **OK** — passed.
- **REFUSE** — the subject is rejected on this signal.
- **SYSTEM_ERROR** — a technical failure (not a verdict about the subject).
- **special** — OK+message (adds a return note) or IGNORE.

| Code | Message | API | HTTP | Bucket |
|---|---|---|---|---|
| 92 | Found info. The sides of the documents were sent inverted. | VERIFYID | 200 | OK |
| 78 | Info aggregated. | AGGREGATION | 200 | (n/a) |
| 77 | Image analysed in Manual Fallback. | VERIFYID | 200 | (n/a) |
| 75 | Requisition sended to Manual Fallback. | VERIFYID | 200 | (n/a) |
| 70 | Found info | VERIFYID | 200 | OK |
| 40 | Found info to classify | CLASSIFYID | 200 | OK |
| -118 | Default client configuration not set | VERIFYID | 412 | SYSTEM_ERROR |
| -323 | The TicketId sended is invalid or don't exist. | AGGREGATION | 400 | SYSTEM_ERROR |
| -324 | The aggregation type sended is invalid or don't exist. | AGGREGATION | 400 | SYSTEM_ERROR |
| -325 | No documents were found to aggregate | AGGREGATION | 200 | OK |
| -410 | An error occurred during the Classify service execution | CLASSIFYID | 512 | SYSTEM_ERROR |
| -411 | No DOC picture was provided to classify | CLASSIFYID | 400 | SYSTEM_ERROR |
| -412 | No info was found to classify the provided picture | CLASSIFYID | 200 | OK |
| -413 | The DOC picture is not on base64 or URL format | CLASSIFYID | 400 | SYSTEM_ERROR |
| -700 | The face picture and the document picture does not match | VERIFYID | 200 | REFUSE |
| -701 | An error occurred during the OCR service execution | VERIFYID | 512 | SYSTEM_ERROR |
| -702 | No DOC picture was provided | VERIFYID | 400 | SYSTEM_ERROR |
| -703 | No facial picture was provided | VERIFYID | 400 | REFUSE |
| -704 | No info was found on the provided picture | VERIFYID | 200 | OK |
| -705 | The DOC picture is not on correct base64 | VERIFYID | 400 | SYSTEM_ERROR |
| -706 | The Facial picture is not on correct base64 | VERIFYID | 400 | SYSTEM_ERROR |
| -718 | No Doctype was provided. | VERIFYID | 400 | SYSTEM_ERROR |
| -730 | Missing mandatory parameters for SerPro API Call | VERIFYID | 200 | SYSTEM_ERROR |
| -731 | Missing Serpro Token | VERIFYID | 401 | SYSTEM_ERROR |
| -732 | Found info in OCR, but some error occurred during SerproAPI | VERIFYID | 200 | SYSTEM_ERROR |
| -733 | The DocType provided does not exist. | VERIFYID | 400 | VALIDATION_ERROR |
| -901 | Document Birthday and Official Birthday does not match | VERIFYID | 200 | REFUSE |
| -902 | Age is under eighteen | VERIFYID | 200 | REFUSE |
| -903 | Age is above one hundred | VERIFYID | 200 | REFUSE |
| -904 | Diff between first qualification and birthday is under eighteen | VERIFYID | 200 | REFUSE |
| -905 | Diff between first qualification and birthday is above one hundred | VERIFYID | 200 | REFUSE |
| -906 | First qualification date is greater than the valid date | VERIFYID | 200 | REFUSE |
| -907 | Document expired | VERIFYID | 200 | REFUSE |
| -908 | Document is about sixty days or less to expire | VERIFYID | 200 | OK+message |
| -909 | Document has more than five years to expire | VERIFYID | 200 | OK |
| -910 | Birthday date is greater than the expiration date | VERIFYID | 200 | OK+message |
| -911 | Expedition date is greater than the expiration date | VERIFYID | 200 | REFUSE |
| -912 | Birthday date is greater than the expedition date | VERIFYID | 200 | REFUSE |
| -913 | First qualification date is greater than the expedition date | VERIFYID | 200 | REFUSE |
| -914 | First qualification date is greater than the birthday date | VERIFYID | 200 | REFUSE |
| -915 | The size of the image you are trying to execute is too large | VERIFYID | 400 | SYSTEM_ERROR |
| -917 | (no message — undocumented) | VERIFYID | 400 | IGNORE (log for analysis) |
| -918 | An error occurred during image processing | VERIFYID | 512 | SYSTEM_ERROR |
| -922 | Document has more than three years to expire | VERIFYID | 200 | OK |
| -923 | Document has more than ten years to expire | VERIFYID | 200 | OK |
| -924 | Suspicious information | VERIFYID | 200 | REFUSE |
| -925 | Identical image previously submitted | VERIFYID | 200 | OK |

## Notes
- `-917` is undocumented and has no message. Do NOT let it affect the result;
  LOG it for future analysis (decision per ADR 0009).
- `OK+message` codes (-908, -910) pass but carry a note that must be surfaced
  to the client in the response message.
- These codes are consumed by the aggregation machine in rules.md. Success
  codes are kept in config (ADR 0008), not hardcoded.
