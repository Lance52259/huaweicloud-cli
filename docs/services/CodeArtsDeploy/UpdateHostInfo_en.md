# UpdateHostInfo

This API is used to edit host information in a host cluster by ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --host_id
    required    string    path    Host ID
  --host_name
    required    string    body    Host name
  --ip
    required    string    body    ip
  --port
    required    integer    body    port
  --as_proxy
    optional    boolean    body    Proxy host or not
  --authorization.password
    optional    string    body    Password. When the authentication type is 0, the password is mandatory.
  --authorization.private_key
    optional    string    body    Key. When the authentication type is 1, the key is mandatory.
  --authorization.trusted_type
    optional    integer    body    Authentication type. The value 0 indicates password authentication, and the value 1 indicates key authentication.
  --authorization.username
    optional    string    body    User name. The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --install_icagent
    optional    boolean    body    Whether to install ICAgent
  --proxy_host_id
    optional    string    body    Proxy host ID
  --sync
    optional    boolean    body    Whether to sync host information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateHostInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "as_proxy": false,
    "authorization": {
      "password": "pwd",
      "private_key": "privatekey",
      "trusted_type": 0,
      "username": "username"
    },
    "host_name": "test",
    "install_icagent": false,
    "ip": "10.21.155.245",
    "port": 22,
    "proxy_host_id": "1ac4c4c4870441b8befb031587fa64bc",
    "sync": false
  },
  "path": {
    "group_id": "value",
    "host_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "a94facdc4b1e40d799dbe6de91167072",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
