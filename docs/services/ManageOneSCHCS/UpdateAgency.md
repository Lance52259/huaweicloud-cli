# UpdateAgency

修改委托。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/vdc-agencies/06b38f8a54f7454d92c7768c627019ab"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/vdc-agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    委托ID。
  --agency.description
    optional    string    body    委托描述信息，不能包含<或>字符，长度0到255个字符。
  --agency.display_name
    optional    string    body    委托显示名称。
  --agency.trust_domain_id
    optional    string    body    被委托方租户ID。trust_domain_name和trust_domain_id至少填写一个，如果trust_domain_id和trust_domain_name都填写，则优先校验trust_domain_name。
  --agency.trust_domain_name
    optional    string    body    被委托方租户名。trust_domain_name和trust_domain_id至少填写一个，如果trust_domain_id和trust_domain_name都填写，则优先校验trust_domain_name。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateAgency --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency": {
      "description": "value",
      "display_name": "value",
      "trust_domain_id": "value",
      "trust_domain_name": "value"
    }
  },
  "path": {
    "agency_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": {
    "create_time": "2023-03-07 01:39:08.0",
    "description": "",
    "domain_id": "ffc8ff410bed405db4574a237213247e",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "40fe40c1e4d44e42820a83079a984d7f",
    "name": "agency-test",
    "trust_domain_id": "f064516f12964af4925a67852e104b76",
    "trust_domain_name": "xxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
