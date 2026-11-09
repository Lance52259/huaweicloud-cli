# UpdateKafkaPortProtocol

This API is used to modify private or public access for Kafka.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/plain-ssl-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --enable
    required    boolean    body    - **true**: Enable
    - **false**: Disable
  --protocol
    required    string    body    Access modes to be enabled or disabled.
  --pass_word
    optional    string    body    Password is required when SASL is enabled for the first time.
  --sasl_enabled_mechanisms.[N]
    optional    array<string>    body    Authentication mechanism used after SASL is enabled. Validated only when SASL is enabled for the first time. Reuses are invalid.
    - **PLAIN**: simple username and password verification.
    - **SCRAM-SHA-512**: user credential verification, which is more secure than **PLAIN**.
  --user_name
    optional    string    body    Username is required when SASL is enabled for the first time. After an instance is created, disabling SASL does not delete the created user. Enabling SASL again does not require the username and an entered username will be invalid.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka UpdateKafkaPortProtocol --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateKafkaPortProtocol --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable": true,
    "pass_word": "string",
    "protocol": "private_plain_enable",
    "sasl_enabled_mechanisms": [
      {}
    ],
    "user_name": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka UpdateKafkaPortProtocol --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Background task ID.
  protocol
    string    Enabling or disabling the Kafka access mode.
  enable
    boolean    Enablement or disablement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": true,
  "job_id": "ff8080828bdc0f64018bdcadfd8f00d7",
  "protocol": "private_sasl_ssl_enable"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
