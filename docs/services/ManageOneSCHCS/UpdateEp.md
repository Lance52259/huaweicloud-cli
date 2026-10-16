# UpdateEp

修改企业项目。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/v1.0/enterprise-projects/5aa119a8-d25b-45a7-8d1b-88e127885635"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|90次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /v1.0/enterprise-projects/{{enterprise_project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目 ID。
  --name
    required    string    body    只能由中文字符、英文字母（a~zA~Z）、数字（0~9）、下划线（_）、中划线（-）组成，且长度为[1-64]个字符。名称不能修改为default（不区分大小写），且在domain内唯一。
  --description
    optional    string    body    描述，长度在0-512之间，不能包含"<"和">"。
```

## 请求示例

```bash
hcloud ManageOneSCHCS UpdateEp --cli-profile=profileName --enterprise_project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_project": {
    "created_at": "2016-03-28T00:00:00Z",
    "delete_flag": true,
    "description": "描述",
    "domain_id": "domainId",
    "domain_name": "domainName",
    "id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
    "name": "enterprise_project1",
    "project_id": "projectId",
    "project_name": "projectName",
    "status": 1,
    "type": "prod",
    "updated_at": "2016-03-28T00:00:00Z",
    "vdc_id": "vdcId",
    "vdc_name": "vdcName"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
