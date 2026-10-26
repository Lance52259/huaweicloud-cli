# UpdateEnterpriseProject

修改配额单元。

curl调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|180次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    path    配额单元ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --enterprise_project
    required    object    body    更新配额单元请求。
  --enterprise_project.domain_id
    required    string    body    所属租户ID,此参数不支持修改。
  --enterprise_project.end_time
    required    integer    body    项目有效期结束时间。
  --enterprise_project.name
    required    string    body    配额单元名称.长度为1-64位，只能由英文字母、中文、数字、中划线、下划线、点、空格和英文括号组成。不能以小数点和空格开头，不能以空格结尾。
  --enterprise_project.start_time
    required    integer    body    项目有效期开始时间。
  --enterprise_project.description
    optional    string    body    描述，长度在1-255之间，不能包含"<"和">"。
  --enterprise_project.owner_id
    optional    string    body    负责人 ID。只能包含小写字母、数字、中划线，长度在1-64之间。
  --enterprise_project.type
    optional    string    body    配额单元类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enterprise_project": {
      "description": "value",
      "domain_id": "value",
      "end_time": 1,
      "name": "value",
      "owner_id": "value",
      "start_time": 1,
      "type": "value"
    }
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
