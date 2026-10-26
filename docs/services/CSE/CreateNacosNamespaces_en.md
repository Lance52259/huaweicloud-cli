# CreateNacosNamespaces

This API is used to create the nacos namespace.

- Service: CSE (CSE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/nacos/v1/console/namespaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    required    string    header    Enterprise project ID.
  --x-engine-id
    required    string    header    Instance ID of an exclusive microservice engine.
  --customNamespaceId
    required    string    query    Namespace ID. The value can contain a maximum of 128 characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  --namespaceName
    required    string    query    Namespace name. The value can contain a maximum of 128 characters, excluding @, #, $, %, ^, &, and *.
  --namespaceDesc
    optional    string    query    Namespace description. The value can contain a maximum of 256 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE CreateNacosNamespaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE CreateNacosNamespaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "customNamespaceId": "value",
    "namespaceDesc": "value",
    "namespaceName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE CreateNacosNamespaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
