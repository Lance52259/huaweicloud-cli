# PublishHttpDetect

Specifies the HTTP or HTTPS detection messages sent based on topics. These messages are used to check whether the current HTTP or HTTPS endpoint is available and whether the SMN egress can access the endpoint.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/detection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --endpoint
    required    string    body    Specifies the endpoint address to be detected. The address must start with **http://** or **https://** and cannot be left blank.
  --protocol
    required    string    body    Specifies the protocol type. Only **http** and **https** are supported. This field cannot be left blank.
  --extension.header.{*}
    optional    string    body    The header must meet the following requirements:
    1. **key** can contain only letters, digits, and hyphens (-). A hyphen cannot be used consecutively or at the beginning or end of a key.
    2. A maximum of 10 key/value pairs are allowed.
    3. **key** must start with a letter and cannot start with **x-smn**. Examples: **abc** or **x-abc**
    4. The total length of all key/value pairs cannot exceed 1,024 characters.
    5. **key** is case insensitive.
    6. **key** must be unique.
    7. **value** can contain only ASCII characters and spaces. Other Unicode characters are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN PublishHttpDetect --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN PublishHttpDetect --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "endpoint": "http://172.20.0.51:32000/http_notify",
    "extension": {
      "header": {
        "{*}": "value"
      }
    },
    "protocol": "http"
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN PublishHttpDetect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  task_id
    string    Specifies the detection task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "adc82efa7e0042899722531681b1959a",
  "task_id": "adc82efa7e0042899722531681b1959a"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00011004",
  "error_msg": "Parameter: Extension is invalid. Http header key is invalid.",
  "request_id": "373cdb9696e44454832ea02e61a2c689"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
