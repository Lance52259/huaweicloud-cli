# ShowVaultSummary

查看租户Vault的统计信息

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/vaults-summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    结束时间,格式为“yyyy-mm-ddThh:mm:ssZ”
  --enterprise_project_id
    optional    string    query    企业项目Id
  --region_id
    optional    string    query    区域regionId
  --start_time
    optional    string    query    开始时间,格式为“yyyy-mm-ddThh:mm:ssZ”
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ShowVaultSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowVaultSummary --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "enterprise_project_id": "value",
    "region_id": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ShowVaultSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list_vault_summary.[N].domain_id
    string    账号ID
  list_vault_summary.[N].time_stamp
    integer    时间戳
  list_vault_summary.[N].vault_summary_list.[N].vault_object_type
    string    vault的类型
  list_vault_summary.[N].vault_summary_list.[N].vault_count
    integer    vault的数量
  list_vault_summary.[N].vault_summary_list.[N].vault_sum_size
    integer    vault的大小
  list_vault_summary.[N].vault_summary_list.[N].vault_used_size
    integer    vault的使用大小
  list_vault_summary.[N].vault_summary_list.[N].vault_utilization_rate
    number    vault的使用率
  list_vault_summary.[N].vault_summary_count
    integer    存储库summary数量
  list_vault_summary.[N].vault_summary_size
    integer    存储库summary全部容量大小，单位GB。
  list_vault_summary.[N].vault_summary_used
    integer    存储库summary已用容量大小，单位MB。
  list_vault_summary.[N].vault_average_utilization_rate
    number    存储库summary容量使用率
  count
    integer    存储库数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "list_vault_summary": [
    {
      "domain_id": "06dde4de1800d3f50f52c002xxxxxxxx",
      "time_stamp": 1746144000000,
      "vault_average_utilization_rate": 0.05846153846153846,
      "vault_summary_count": 8,
      "vault_summary_list": [
        {
          "vault_count": 6,
          "vault_object_type": "Server",
          "vault_sum_size": 450,
          "vault_used_size": 38,
          "vault_utilization_rate": 0.08444444444444445
        },
        {
          "vault_count": 2,
          "vault_object_type": "Volume",
          "vault_sum_size": 200,
          "vault_used_size": 0,
          "vault_utilization_rate": 0
        }
      ],
      "vault_summary_size": 650,
      "vault_summary_used": 38
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
