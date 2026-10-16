# ShowLogConvergeConfig

只能由组织管理员或者委托管理员调用    获取组织成员汇聚配置

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/lts/log-converge-config/{{member_account_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --member_account_id
    required    string    path    成员帐户ID
```

## 请求示例

```bash
hcloud LTS ShowLogConvergeConfig --cli-profile=profileName --project_id=value --member_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
