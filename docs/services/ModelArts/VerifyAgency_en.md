# VerifyAgency

Verify whether the current user has the right to use the specified agency. This verification only supports agencies delegated to the ModelArts service. The verification is determined through the PDP5 iam:agencies:pass authentication.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/atelier/agency/verify`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_name
    required    string    body    **Parameter Explanation**:
        Authorization content.
      - When the authorization type is delegation, this field is the name of the delegation.
      - When the authorization type is an access key, this field is the access key ID (AK).
    
    **Value Range**: The length is limited to 64 characters.
```

## Examples

```bash
hcloud ModelArts VerifyAgency --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_authorized
    boolean    Does the party have the right to use the delegation? true indicates the right is granted, while false indicates the right is not granted.
  agency_name
    string    **Parameter Explanation**:
        Authorization content.
      - When the authorization type is delegation, this field is the name of the delegation.
      - When the authorization type is an access key, this field is the access key ID (AK).
    
    **Value Range**: The length is limited to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "modelarts_agency",
  "is_authorized": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
