# GenerateRandomPassword

Generate Random Password

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/generate-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --exclude_characters
    optional    string    body    Characters to be excluded
  --exclude_lowercase
    optional    boolean    body    Whether to exclude lowercase characters, default value: false
  --exclude_numbers
    optional    boolean    body    Whether to exclude numbers, default value: false
  --exclude_punctuation
    optional    boolean    body    Whether to exclude punctuation, default value: false
  --exclude_uppercase
    optional    boolean    body    Whether to exclude uppercase characters, default value: false
  --include_space
    optional    boolean    body    Whether to include space, default value: false
  --length
    optional    integer    body    Length, default value: 32
  --password_policy_name
    optional    string    body    Password policy name
  --require_each_included_type
    optional    boolean    body    Whether to include each type those can be included, default value: false
```

## Examples

1. Run `hcloud CSMS GenerateRandomPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS GenerateRandomPassword --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "exclude_characters": "value",
    "exclude_lowercase": true,
    "exclude_numbers": true,
    "exclude_punctuation": true,
    "exclude_uppercase": true,
    "include_space": true,
    "length": 1,
    "password_policy_name": "value",
    "require_each_included_type": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSMS GenerateRandomPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  password
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
