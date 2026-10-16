# ShowApprovalProcess

Querying the approval process of an process interconnection.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/approval/v3.0/adapter/process`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ManageOneSCHCS ShowApprovalProcess --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "processes": [
    {
      "id": "1902ee5f-c6b9-4958-b93f-179d8d373171",
      "level": 2,
      "process_name": "fwx_test0805",
      "remark": "",
      "steps": [
        {
          "step_id": 1,
          "step_users": [
            {
              "approval_user_id": "ca1403399e2a4e62833b7508d35f6408",
              "approval_user_name": "fwx_admin"
            },
            {
              "approval_user_id": "b3c3c44132b142b0bad18f074208c5c8",
              "approval_user_name": "sh_001"
            }
          ]
        },
        {
          "step_id": 2,
          "step_users": [
            {
              "approval_user_id": "dab7ffaaed3946ffa3d9d91c2032d494",
              "approval_user_name": "fwx_zh"
            }
          ]
        }
      ]
    },
    {
      "id": "4f1e0d51-fa9d-409c-aa61-294f6f7568da",
      "level": 1,
      "process_name": "zx_adm",
      "remark": "",
      "steps": [
        {
          "step_id": 1,
          "step_users": [
            {
              "approval_user_id": "0e2a94a3cabc4924b0432801787e8bb0",
              "approval_user_name": "zx_adm"
            }
          ]
        }
      ]
    },
    {
      "id": "5ac2ca59-7620-4f94-ab0b-2aae7bd3916b",
      "level": 0,
      "process_name": "test_adm",
      "remark": "",
      "steps": []
    }
  ],
  "total": "3"
}
```

## Common Error Codes

No built-in error code data for this service.
