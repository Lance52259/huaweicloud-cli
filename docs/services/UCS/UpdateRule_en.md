# UpdateRule

Updating a permission policy

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/permissions/rules/{{ruleid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ruleid
    required    string    path    Permission policy ID
  --spec.contents.[N].resources.[N]
    optional    array<string>    body    Resource list
  --spec.contents.[N].verbs.[N]
    optional    array<string>    body    Action list
  --spec.description
    optional    string    body    Permission policy description
  --spec.iamUserIDs.[N]
    optional    array<string>    body    IAM user information associated with the permission policy
  --spec.type
    optional    string    body    Permission policy type. The value can be **readonly**, **develop**, **admin**, or **custom**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "spec": {
      "contents": [
        {
          "resources": [
            {}
          ],
          "verbs": [
            {}
          ]
        }
      ],
      "description": "string",
      "iamUserIDs": [
        {}
      ],
      "type": "string"
    }
  },
  "path": {
    "ruleid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
