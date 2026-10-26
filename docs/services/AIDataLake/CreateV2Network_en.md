# CreateV2Network

Create Network. Resources under this workspace will use this network configuration. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --cidr_in_vpc
    optional    string    body    **Parameter Description**: Route CIDR range, standard IPv4 format.
    **Value Range**: Allowed CIDR range is 10.0.0.0~10.255.0.0/8~22,172.16.0.0~172.31.0.0/12~22,192.168.0.0~192.168.0.0/16~22。
```

## Examples

```bash
hcloud AIDataLake CreateV2Network --cli-profile=profileName --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    -
  vpc_cidr
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "vpc_cidr": "10.0.0.0/8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
