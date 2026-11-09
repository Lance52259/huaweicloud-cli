# CreateGeneralToken

Obtaining an access token (for common authentication). The token is valid for 24 hours.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v1/general/auth/token`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --gateway_bind
    required    string    body    **Definition**
    Gateway binding address
    **Constraints**
    Mandatory
    **Range**
    The value must be a valid IP address or domain name.
    **Default Value**
    N/A
  --gateway_mode
    required    string    body    **Definition**
    Gateway mode
    **Constraints**
    Mandatory
    **Range**
    - local
    - remote
    
    **Default Value**
    N/A
  --gateway_port
    required    integer    body    **Definition**
    Gateway port
    **Constraints**
    Mandatory
    **Range**
    1 ~ 65535
    **Default Value**
    N/A
  --host_ip
    required    string    body    **Definition**
    Server IP address
    **Constraints**
    Mandatory. Private IP address of the server
    **Range**
    A valid IPv4 or IPv6 address
    **Default Value**
    N/A
  --hostname
    required    string    body    **Definition**
    Host name.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 255 characters.
    **Default Value**
    N/A
  --install_key
    required    string    body    **Definition**
    Installing secrets
    **Constraints**
    Mandatory
    **Range**
    The format is ik_prefix + Random string.
    **Default Value**
    N/A
  --cluster_id
    optional    string    body    **Definition**
    Cluster ID
    **Constraints**
    This parameter is optional. This parameter is available only in cluster scenarios.
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --container_id
    optional    string    body    **Definition**
    Container ID, which is used to identify the agent running in the container environment.
    **Constraints**
    This parameter is optional. This parameter is available only in container scenarios.
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --mac_address
    optional    string    body    **Definition**
    MAC address
    **Constraints**
    N/A
    **Range**
    The format is XX:XX:XX:XX:XX:XX (six groups of hexadecimal numbers separated by colons).
    **Default Value**
    N/A
  --namespace_id
    optional    string    body    **Definition**
    Namespace ID
    **Constraints**
    This parameter is optional. This parameter is available only in cluster scenarios.
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --pod_id
    optional    string    body    **Definition**
    POD ID
    **Constraints**
    This parameter is optional. This parameter is available only in cluster scenarios.
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateGeneralToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateGeneralToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "container_id": "string",
    "gateway_bind": "string",
    "gateway_mode": "local",
    "gateway_port": 0,
    "host_ip": "string",
    "hostname": "string",
    "install_key": "string",
    "mac_address": "string",
    "namespace_id": "string",
    "pod_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateGeneralToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  access_token
    string    **Definition**
    Access token in JWT format.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 32,768 characters.
    **Default Value**
    N/A
  agent_id
    string    **Definition**
    Unique ID of an agent, in UUID format. The value is obtained by calling the POST /v1/agent/auth/token API.
    **Constraints**
    N/A
    **Range**
    The value is a string of 36 characters in the format of xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (a hexadecimal string of 8-4-4-4-12).
    **Default Value**
    N/A
  expires_in
    integer    **Definition**
    Token validity (s)
    **Constraints**
    N/A
    **Range**
    The minimum value is 60 and the maximum value is 604800 (7 days).
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiJ9.eyJyb2xlIjoiYWdlbnQiLCJpZCI6IjI0NGE5Y2YxLWJiYzctM2M1Ny04NDRhLTJmMjdmNTEzYTM0MCIsInN1YiI6Imh0dHAtdG9rZW4iLCJpc3MiOiJtYXN0ZXIiLCJpYXQiOjE3ODc5MDAyODksImV4cCI6MTc4Nzk4NjY5MH0.V4JHNED7k8d1ogKw4Mh9Fs1ZmWdOENFG1HXO5gIfh_0",
  "agent_id": "244a9cf1-bbc7-3c57-844a-2f27f513a340",
  "expires_in": 86400
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
