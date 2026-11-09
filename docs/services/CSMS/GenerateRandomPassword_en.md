# GenerateRandomPassword

Generate Random Password

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/generate-password`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS GenerateRandomPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS GenerateRandomPassword --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "exclude_characters": "string",
    "exclude_lowercase": true,
    "exclude_numbers": true,
    "exclude_punctuation": true,
    "exclude_uppercase": true,
    "include_space": true,
    "length": 0,
    "password_policy_name": "string",
    "require_each_included_type": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS GenerateRandomPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
