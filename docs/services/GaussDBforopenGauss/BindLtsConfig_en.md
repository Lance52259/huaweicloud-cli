# BindLtsConfig

This API is used to associate an instance with an LTS log stream.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/logs/lts-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
      - zh-cn
      - en-us
    
    **Default Value**:
    en-us
  --list.[N].instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --list.[N].log_type
    required    string    body    **Definition**:
    Log type.
    **Constraints**:
    N/A
    **Range**:
    - audit_log：audit_log.
    
    **Default Value**:
    N/A
  --list.[N].lts_group_id
    required    string    body    **Definition**:
    LTS log group ID.
    **Constraints**:
    N/A
    **Range**:
    You can obtain the log group ID by calling the LTS API [Querying All Log Groups of an AccountQuerying All Log Groups of an Account](https://support.huaweicloud.com/api-lts/ListLogGroups.html).
    **Default Value**:
    N/A
  --list.[N].lts_stream_id
    required    string    body    **Definition**:
    LTS log stream ID.
    **Constraints**:
    N/A
    **Range**:
    You can obtain the log stream ID by calling the LTS API [Querying All Log Streams in a Specified Log GroupQuerying All Log Streams in a Specified Log Group](https://support.huaweicloud.com/api-lts/ListLogStream.html).
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss BindLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss BindLtsConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "list": [
      {
        "instance_id": "string",
        "log_type": "audit_log",
        "lts_group_id": "string",
        "lts_stream_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss BindLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    ID of the job for creating an instance.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "5cbb8a90-2253-4cff-8a13-49aa8f31dfb5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
