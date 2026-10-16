# CheckNoNewAccess

Check new access granted by Policy.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/policies/check-no-new-access`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
