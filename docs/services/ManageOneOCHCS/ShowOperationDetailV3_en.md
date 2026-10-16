# ShowOperationDetailV3

API for querying operation detail V3.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v3/operations/{{operationId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --operationId
    required    string    path    Indicates the operation ID.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowOperationDetailV3 --cli-profile=profileName --operationId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "cloudService": "ManageOne",
    "cloudServiceVersion": "1.0",
    "createdBy": "bss_admin",
    "createdTime": 1704197643000,
    "description": "test_name",
    "execEnv": "remote",
    "execution": {
      "content": "echo 'hello, autoops'",
      "language": "shell",
      "runner": "opsuser",
      "timeoutSeconds": "300"
    },
    "id": "0F46116056654CFEB2496AFEC21D1B28",
    "inputs": [
      {
        "defaultValue": "ManageOne",
        "description": "product name",
        "encrypted": false,
        "id": 123,
        "name": "product_name",
        "nameTip": "product name",
        "paramExtValues": [],
        "paramType": "text",
        "required": true,
        "validateRule": "[a-zA-Z0-9]{2,30}"
      },
      {
        "defaultValue": "1730535034000",
        "description": "published time",
        "encrypted": false,
        "id": 123,
        "name": "published_time",
        "nameTip": "published time",
        "paramExtValues": [],
        "paramType": "date",
        "required": true,
        "validateRule": null
      }
    ],
    "lastModifiedBy": "bss_admin",
    "lastModifiedTime": 1704197643000,
    "name": "test_name",
    "operationType": "builtin",
    "outputs": [
      {
        "description": "execute_result",
        "encrypted": false,
        "id": 803,
        "name": "execute_result",
        "paramType": "text"
      }
    ],
    "packageName": "ManageOne",
    "packageVersion": "1.0",
    "resourceLimit": {
      "limits": [
        {
          "limitResourceType": "memory",
          "limitType": "absolute",
          "value": "10"
        },
        {
          "limitResourceType": "cpu",
          "limitType": "absolute",
          "value": "1"
        }
      ],
      "policy": "default"
    },
    "status": "published",
    "userIdentity": "mo_es_allocation_shard",
    "version": 0
  }
]
```

## Common Error Codes

No built-in error code data for this service.
