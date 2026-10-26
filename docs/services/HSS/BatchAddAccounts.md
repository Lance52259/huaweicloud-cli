# BatchAddAccounts

批量添加账号。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/setting/account/accounts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchAddAccounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchAddAccounts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchAddAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
