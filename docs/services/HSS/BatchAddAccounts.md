# BatchAddAccounts

批量添加账号。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/setting/account/accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --data_list.[N].account_id
    optional    string    body    账号ID
  --data_list.[N].account_name
    optional    string    body    账号名称
  --data_list.[N].organization_id
    optional    string    body    组织Id
```

## 请求示例

1. 执行 `hcloud HSS BatchAddAccounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchAddAccounts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_list": [
      {
        "account_id": "value",
        "account_name": "value",
        "organization_id": "value"
      }
    ]
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS BatchAddAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_all_legal_count
    boolean    批量添加账号结果
      - true ：成功
      - false ：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_all_legal_count": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
