# CheckNoNewAccess

Check new access granted by Policy.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/policies/check-no-new-access`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --existing_policy_document
    required    string    body    JSON policy document
  --new_policy_document
    required    string    body    JSON policy document
  --policy_type
    required    string    body    Type of the policy to be validated.
    - **identity_policy**: identity policy
    - **agency_trust_policy**: agency trust policy
    - **bucket_policy**: bucket policy
```

## Examples

```bash
hcloud IAMAccessAnalyzer CheckNoNewAccess --cli-profile=profileName --existing_policy_document=value --new_policy_document=value --policy_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Whether the updated policy allows new access
  check_result
    string    Findings generated for the new access.
    - **pass**: There are no new access permissions.
    - **fail**: New access permissions are added.
  reasons.[N].description
    string    Description of the inference on the check findings
  reasons.[N].statement_id
    string    SID of the new permission statement
  reasons.[N].statement_index
    integer    Index of the new permission statement, starting from 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": "fail",
  "message": "The modified permissions grant new access compared to your existing policy.",
  "reasons": [
    {
      "description": "New access in the statement with sid: {statement_sid}.",
      "statement_id": "{statement_sid}",
      "statement_index": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
