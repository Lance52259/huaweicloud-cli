# RegisterClusterGroup

This API is used to create a fleet. You can select clusters during fleet creation.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --metadata.name
    required    string    body    Fleet name
  --spec.clusterIds.[N]
    optional    array<string>    body    ID of the associated cluster
  --spec.description
    optional    string    body    Fleet description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS RegisterClusterGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS RegisterClusterGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "metadata": {
      "name": "string"
    },
    "spec": {
      "clusterIds": [
        {}
      ],
      "description": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS RegisterClusterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    Fleet UID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "uid": "6efb4a18-2fa4-11ee-ad1d-0255ac1001c4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
