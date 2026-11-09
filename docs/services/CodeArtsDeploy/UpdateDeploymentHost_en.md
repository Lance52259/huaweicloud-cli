# UpdateDeploymentHost

This interface is used to modify host information based on the host ID. This interface will no longer be maintained after September 30, 2024.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
  --host_id
    required    string    path    Host ID
  --as_proxy
    required    boolean    body    Indicates whether the host is an agent host.
  --authorization.trusted_type
    required    integer    body    Authentication type. The value 0 indicates password authentication, and the value 1 indicates key authentication.
  --authorization.username
    required    string    body    User name. The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --host_name
    required    string    body    Host Name
  --ip
    required    string    body    Enter an elastic IP address in the format of 161.17.101.12.
  --port
    required    integer    body    SSH port, for example, 22.
  --authorization.password
    optional    string    body    Password. When the authentication type is 0, the password is mandatory.
  --authorization.private_key
    optional    string    body    Key. When the authentication type is 1, the key is mandatory.
  --install_icagent
    optional    boolean    body    Application Operations Management (AOM) is enabled for free to provide metric monitoring, log query, and alarm functions. (The ICAgent is automatically installed and supports only HUAWEI CLOUD Linux hosts.)
  --proxy_host_id
    optional    string    body    Agent ID
  --sync
    optional    boolean    body    Specifies whether to synchronize the password of the current host to the hosts with the same IP address, user name, and port number in other host clusters in the same project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateDeploymentHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateDeploymentHost --skeleton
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
    "install_icagent": true,
    "ip": "10.21.155.245",
    "port": 22,
    "proxy_host_id": "1ac4c4c4870441b8befb031587fa64bc",
    "sync": true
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
hcloud CodeArtsDeploy UpdateDeploymentHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  host_id
    string    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_id": "300d6d2e53624d0da08b182099ad10f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
