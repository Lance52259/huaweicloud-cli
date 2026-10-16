# AssumeAgency

This API is used to obtain a temporary security credential through an agency or trust agency. The temporary security credential can be used to control access to cloud resources.

- Service: STS (STS)
- API Version: v1
- Request: `POST /v5/agencies/assume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**:
    **security_token** field of a temporary security credential.
    
    **Constraints**:
    When an API is called using a temporary security credential, the HTTP header **X-Security-Token** must be provided.
    
    **Range**:
    N/A
    
    **Default Value**:
    N/A
  --agency_session_name
    required    string    body    **Definition**:
    Name of the assumed-agency session.
    
    **Constraints**:
    The value contains 2 to 128 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --agency_urn
    required    string    body    **Definition**:
    URN of a target agency.
    
    **Constraints**:
    The value contains 0 to 1,500 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --duration_seconds
    optional    integer    body    **Definition**:
    Validity period (in seconds) of the obtained temporary security credential.
    
    **Constraints**:
    Note that the duration must be less than the maximum session duration set for the agency and cannot exceed 3,600 seconds when the X-Security-Token header is carried.
    
    **Range**:
    The value ranges from 900 to 43200.
    
    **Default Value**:
    The default value is 3600.
  --external_id
    optional    string    body    **Definition**:
    External ID, which prevents confused deputy issues.
    
    **Constraints**:
    The value contains 2 to 1,224 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --policy
    optional    string    body    **Definition**:
    Custom policy. The permission scope of the temporary security credential obtained in this session cannot exceed the permissions specified in the custom policy.
    
    **Constraints**:
    The value contains 2 to 2,048 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --policy_ids.[N]
    optional    array<string>    body    **Definition**:
    List of preset policies. The permission scope of the temporary security credential obtained in this session cannot exceed the permissions specified in the preset policies.
    
    **Constraints**:
    N/A
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --serial_number
    optional    string    body    **Definition**:
    Serial number of the MFA device bound to the caller.
    
    **Constraints**:
    The value contains 9 to 256 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --source_identity
    optional    string    body    **Definition**:
    Identity declared by the initial caller in the call chain.
    
    **Constraints**:
    The value contains 2 to 64 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --tags.[N].key
    optional    string    body    **Definition**:
    Tag key.
    
    **Constraints**:
    The value contains 1 to 128 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --tags.[N].value
    optional    string    body    **Definition**:
    Tag value, which can be an empty string but cannot be null.
    
    **Constraints**:
    The value contains 0 to 255 characters.
    
    **Range**:
    The value can be an empty string but cannot be null.
    
    **Default Value**:
    N/A.
  --token_code
    optional    string    body    **Definition**:
    6-digit code of the MFA device bound to the caller.
    
    **Constraints**:
    The value contains 6 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --transitive_tag_keys.[N]
    optional    array<string>    body    **Definition**:
    List of tag keys that are continuously transparently transmitted along with the temporary security credential call chain.
    
    **Constraints**:
    N/A.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
```

## Examples

1. Run `hcloud STS AssumeAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud STS AssumeAgency --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_session_name": "value",
    "agency_urn": "value",
    "duration_seconds": 1,
    "external_id": "value",
    "policy": "value",
    "policy_ids": [
      {}
    ],
    "serial_number": "value",
    "source_identity": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "token_code": "value",
    "transitive_tag_keys": [
      {}
    ]
  }
}
```

```bash
hcloud STS AssumeAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{domain_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
