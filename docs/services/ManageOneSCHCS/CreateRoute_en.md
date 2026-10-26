# CreateRoute

Adding routes to database

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"protocols": ["http"],"methods": ["PUT"],"regexPriority": 222,"serviceId": "123456666"}" -X POST "https://{endpoint}/silvan/rest/v1.0/routes"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /silvan/rest/v1.0/routes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --protocols.[N]
    required    array<string>    body    Indicates the request protocols allowed by the route. The protocols include HTTP and HTTPS.
  --service.id
    required    string    body    Service ID. The IDs must be unique, which consists of upper and lower case English characters, numbers, and "-", with a length ranging from 1 to 36.
  --hosts.[N]
    optional    array<string>    body    Indicates the domain names matching the route.At least one of the methods, hosts, and paths fields cannot be left blank.
  --methods.[N]
    optional    array<string>    body    Indicates the request methods matching the route.At least one of the methods, hosts, and paths fields cannot be left blank.
  --paths.[N]
    optional    array<string>    body    Indicates the paths matching the route.At least one of the methods, hosts, and paths fields cannot be left blank.
  --preserve_host
    optional    boolean    body    Is a reserved field, which is not used currently.
  --regex_priority
    optional    integer    body    Is a reserved field, which is not used currently.
  --strip_path
    optional    boolean    body    Is a reserved field, which is not used currently.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateRoute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateRoute --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hosts": [
      {}
    ],
    "methods": [
      {}
    ],
    "paths": [
      {}
    ],
    "preserve_host": true,
    "protocols": [
      {}
    ],
    "regex_priority": 1,
    "service": {
      "id": "value"
    },
    "strip_path": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "ae53160f-a24a-4e20-829b-fc74514c8441"
}
```

## Common Error Codes

No built-in error code data for this service.
