# UpdateProject

更新资源空间。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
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
- 请求方式：`PUT /rest/vdc/v3.0/projects/{{project_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --project.attachment_id
    optional    string    body    附件标识，长度为0到36位。
  --project.contract_number
    optional    string    body    资源空间合同编号，长度为0到50位，不能包含“<”和“>”。
  --project.description
    optional    string    body    资源空间描述，长度为0到255位，不能包含“<”和“>”。
  --project.display_name
    optional    string    body    资源空间别名，不能包含“<”和“>”，长度为0到64位。
  --project.is_shared
    optional    boolean    body    是否支持共享，true表示支持，false表示不支持。
  --project.is_support_hws_service
    optional    boolean    body    资源空间是否支持高阶云服务，true表示支持，false表示不支持。
  --project.name
    optional    string    body    资源空间名称，以{region_id}开头，只能由英文字母、中文、数字、中划线、下划线或者英文括号组成。长度范围1到64位。
  --project.owner_id
    optional    string    body    责任人ID，长度为0到32位。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "project": {
      "attachment_id": "value",
      "contract_number": "value",
      "description": "value",
      "display_name": "value",
      "is_shared": true,
      "is_support_hws_service": true,
      "name": "value",
      "owner_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
