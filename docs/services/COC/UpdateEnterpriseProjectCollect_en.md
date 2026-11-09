# UpdateEnterpriseProjectCollect

Update Enterprise Project Collection.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/enterprise-project-collect`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ep_id_list.[N]
    required    array<string>    body    the selected enterprise projects in the collection configuration form the enterprise project collection list
  --id
    required    string    body    unique id
  --user_id
    optional    string    body    user id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateEnterpriseProjectCollect --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateEnterpriseProjectCollect --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ep_id_list": [
      {}
    ],
    "id": "string",
    "user_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateEnterpriseProjectCollect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    cloudcmdb uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "67f377fb82f8e23d90f75574"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
