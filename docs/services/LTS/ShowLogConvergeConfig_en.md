# ShowLogConvergeConfig

This interface can be invoked only by the organization administrator or authorized administrator to obtain the organization member aggregation configuration.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/lts/log-converge-config/{{member_account_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --member_account_id
    required    string    path    Member Account ID
```

## Examples

```bash
hcloud LTS ShowLogConvergeConfig --cli-profile=profileName --project_id=value --member_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1694423493108,
  "id": "f5b6b235-48a2-473c-a1fa-4ddba9ca86d8",
  "log_mapping_config": [
    {
      "log_stream_config": [
        {
          "source_log_stream_id": "55b33967-1971-4521-bf5a-e53e981f3d08",
          "target_log_stream_eps_id": "0",
          "target_log_stream_id": "ebaf8e21-dba6-4697-99b2-6811f109d03f",
          "target_log_stream_name": "stdout-test_huiju",
          "target_log_stream_ttl": 180
        }
      ],
      "source_log_group_id": "c59e2705-5bbf-4f55-8861-92d4e7e7d33f",
      "target_log_group_id": "5adb3025-e663-4cf4-bcf7-7340e79cdbd3",
      "target_log_group_name": "k8s-log-test_paas_apm_z00418070_01"
    },
    {
      "log_stream_config": [
        {
          "source_log_stream_id": "b77c9164-b411-42f4-9d4c-2ca7115496b7",
          "target_log_stream_eps_id": "0",
          "target_log_stream_id": "7120856a-bf15-4f92-8f08-b64bba8c81b1",
          "target_log_stream_name": "stdout-test_huiju",
          "target_log_stream_ttl": 180
        }
      ],
      "source_log_group_id": "77f7e0fc-0ad0-4af0-b1e9-198007d5f993",
      "target_log_group_id": "f8076177-c903-4dcf-85d5-dca9d13e591e",
      "target_log_group_name": "k8s-log-stest_paas_apm_z00418070_01"
    }
  ],
  "management_account_id": "115ba1c5fec44839820795ebefe25f2a",
  "management_project_id": "a5baef478e6840dc9f454bbc00c996c6",
  "member_account_id": "1d26cc8c86a840e28a4f8d0d07852f1d",
  "member_project_id": "2a473356cca5487f8373be891bffc1cf",
  "organization_id": "o-fa9h4ghf0hnpfnq4xd02tah2nxmtugrf",
  "status": "done"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
