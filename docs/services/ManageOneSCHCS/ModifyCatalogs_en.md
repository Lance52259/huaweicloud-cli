# ModifyCatalogs

Modify service catalogs.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X PUT "https://{endpoint}/silvan/rest/v1.0/catalogs/2"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/catalogs/{{seq_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --seq_id
    required    integer    path    the sequence ID of the service catalog
  --css
    required    string    body    The CSS of the service catalog, The value is a string of 1 to 100 characters without < or > or 'or "
  --id
    required    integer    body    Id of service catalog
  --locale
    required    string    body    The language of service catalog, Chinese is "zh-cn", English is "en-us"
  --name
    required    string    body    Name of service catalog, The value is a string of 1 to 100 characters without < or > or 'or "
  --order
    required    integer    body    The order in which service catalogs are arranged
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyCatalogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyCatalogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "css": "value",
    "id": 1,
    "locale": "value",
    "name": "value",
    "order": 1
  },
  "path": {
    "seq_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
