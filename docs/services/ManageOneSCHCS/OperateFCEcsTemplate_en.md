# OperateFCEcsTemplate

Perform operations on an Image, including converting an Image to an ECS, and converting an ECS to an Image.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcecs/templates/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region
    required    string    header    Indicates an region ID.
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the ID of the Cloud Resource Pool.
  --is_template
    required    boolean    body    Indicates the image operation type. Value false indicates an image is converted to an ECS. Value true indicates that an ECS is converted to an image.
  --template_id
    required    string    body    Indicates the image id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "is_template": true,
    "template_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "ac350cc7-523f-4119-8c97-b1e73fc98ee5"
}
```

## Common Error Codes

No built-in error code data for this service.
