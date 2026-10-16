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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS UpdateEpsAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "taskId"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
