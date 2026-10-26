# UpdateEpsAccount

企业项目关联华为云Stack账号。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}"
"https://{endpoint}/rest/vdc/v3.2/federation-hcs/enterprise-projects"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.2/federation-hcs/enterprise-projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --accounts.[N].account_id
    required    string    body    云联邦HCS账户。
  --accounts.[N].action
    required    string    body    对当前账号的操作：绑定时取值add，解绑时取值delete。
  --eps_id
    required    string    body    企业项目 ID。
  --accounts.[N].delete_remote
    optional    boolean    body    取消云联邦设置时，是否删除对端企业项目。
  --accounts.[N].federation_eps_id
    optional    string    body    关联的华为云Stack企业项目 ID，如果是新建企业项目，则该字段为空。
  --accounts.[N].federation_eps_name
    optional    string    body    关联的华为云Stack企业项目名称，如果 federation_eps_id 为空，则会在华为云Stack新建企业项目。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateEpsAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accounts": [
      {
        "account_id": "value",
        "action": "value",
        "delete_remote": true,
        "federation_eps_id": "value",
        "federation_eps_name": "value"
      }
    ],
    "eps_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "taskId"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
