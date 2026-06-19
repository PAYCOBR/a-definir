# FACEMATCH Result Codes — reference table (FACT)

Biometrics (FACEMATCH family) result codes, as documented by BigDataCorp.
Reference FACT, not design. The decision logic that consumes it lives in
1-domain/rules.md. data-api uses the 1:1 variant; other variants (1XN, V2) are
listed for completeness.

Bucket mapping (the four-bucket model, same as VERIFYID — see ADR 0009):
- **OK** — passed.
- **REFUSE** — faces do not match (a verdict).
- **SYSTEM_ERROR** — technical failure (not a verdict).
- **INPUT_ERROR** — caller's fault (bad/missing/identical images) → 4xx.

| Code | Message | Variant | HTTP | Bucket |
|---|---|---|---|---|
| 93 | Success FACEMATCH 1XN | V2 | 200 | OK |
| 82 | Success FACEMATCH | 1XN | 200 | OK |
| 81 | All Pictures Match FACEMATCH | 1X1 | 200 | OK |
| 80 | Face picture match FACEMATCH | 1X1 | 200 | OK |
| 76 | Success FACEMATCH | 1XN | 200 | OK |
| -800 | The face pictures does not match | 1X1 | 200 | REFUSE |
| -801 | An error occurred during the Face Match execution | 1X1 | 512 | SYSTEM_ERROR |
| -802 | No Base Face picture was provided | 1X1 | 400 | INPUT_ERROR |
| -803 | No Comparative Face picture was provided | 1X1 | 400 | INPUT_ERROR |
| -804 | Base Facial image is not on Base64 | 1X1 | 400 | SYSTEM_ERROR |
| -805 | Comparative Facial image is not on Base64 | 1X1 | 400 | SYSTEM_ERROR |
| -806 | The provided image URL is not OK | 1X1 | 400 | INPUT_ERROR |
| -807 | Not enough images were provided | 1X1 | 400 | INPUT_ERROR |
| -808 | No match was found | 1XN | 200 | REFUSE |
| -809 | Image in base64 is incorrect or don't exist | 1XN | 400 | INPUT_ERROR |
| -810 | Image within URL don't exist | 1XN | 400 | INPUT_ERROR |
| -811 | Insufficient input parameters | 1XN | 400 | INPUT_ERROR |
| -812 | Image don't exist | 1XN | 400 | INPUT_ERROR |
| -813 | An error occurred during the FaceMatch execution | 1XN | 512 | SYSTEM_ERROR |
| -814 | One request key is wrong | 1X1 | 400 | SYSTEM_ERROR |
| -815 | There are no faces in the image | 1XN | 200 | INPUT_ERROR |
| -816 | The images sent are identical! | 1X1 | 400 | INPUT_ERROR |
| -817 | No match was found FACEMATCH 1XN | V2 | 200 | INPUT_ERROR |
| -818 | An error occurred during the FaceMatch execution 1XN | V2 | 512 | SYSTEM_ERROR |
| -819 | There are no faces in the image 1XN | V2 | 200 | INPUT_ERROR |
| -820 | Configuration Request Values are out of range 1XN | V2 | 512 | SYSTEM_ERROR |
| -821 | Face collection not registered under subdomain | 1XN | 400 | SYSTEM_ERROR |

## Decision criteria for the 1:1 biometrics stage
- `EstimatedInfo.Similarity` — 0..100, cutoff `>= 90.00` to consider a match.
- `ResultCode` — bucketed per the table above (config holds success codes 80/81).
- `ResultMessage` — NOT validated; carried into the response `analysis_result`
  (ADR 0008: decide by code, never by message).

The stage passes only when BOTH: ResultCode is a success bucket AND Similarity
>= 90.00. The precedence among buckets follows ADR 0009
(VALIDATION/INPUT > SYSTEM_ERROR > REFUSE > OK).
