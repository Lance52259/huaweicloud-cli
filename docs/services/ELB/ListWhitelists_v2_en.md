# ListWhitelists

This API is used to query the whitelists. Filter query and pagination query are supported.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/whitelists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enable_whitelist
    optional    boolean    query    Specifies whether to enable access control. **true**: enabled; **false**: disabled.
  --id
    optional    string    query    Specifies the whitelist ID.
  --limit
    optional    integer    query    Specifies the number of whitelists on each page.
  --listener_id
    optional    string    query    Specifies the ID of the listener to which the whitelist is added.
  --marker
    optional    string    query    Specifies the ID of the whitelist from which pagination query starts, that is, the ID of the last whitelist on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --whitelist
    optional    string    query    Specifies the IP addresses in the whitelist.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListWhitelists/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListWhitelists/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enable_whitelist": true,
    "id": "value",
    "limit": 1,
    "listener_id": "value",
    "marker": "value",
    "page_reverse": true,
    "whitelist": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListWhitelists/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  whitelists.[N].id
    string    Specifies the whitelist ID.
  whitelists.[N].tenant_id
    string    Specifies the ID of the project where the whitelist is used.
  whitelists.[N].listener_id
    string    Specifies the ID of the listener to which the whitelist is added.
  whitelists.[N].enable_whitelist
    boolean    Specifies whether to enable whitelist function for access control. **true**: enabled; **false**: disabled.
  whitelists.[N].whitelist
    string    Specifies the IP addresses in the whitelist. The value can be an IP address, for example, **192.168.10.123**. It can also be a network segment, for example, **192.168.10.1/24**. Separate multiple values with commas (,).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "whitelists": [
    {
      "enable_whitelist": true,
      "id": "eabfefa3fd1740a88a47ad98e132d238",
      "listener_id": "eabfefa3fd1740a88a47ad98e132d238",
      "tenant_id": "eabfefa3fd1740a88a47ad98e132d238",
      "whitelist": "192.168.11.1,192.168.0.1/24,192.168.201.18/8,100.164.0.1/24"
    },
    {
      "enable_whitelist": true,
      "id": "eabfefa3fd1740a88a47ad98e132d326",
      "listener_id": "eabfefa3fd1740a88a47ad98e132d327",
      "tenant_id": "eabfefa3fd1740a88a47ad98e132d436",
      "whitelist": "192.168.12.1,192.168.1.1/24,192.168.203.18/8,100.164.5.1/24"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
