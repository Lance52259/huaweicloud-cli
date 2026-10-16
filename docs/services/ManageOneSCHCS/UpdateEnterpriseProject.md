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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    配额单元ID，只能包含小写字母、数字、中划线，长度在1-36之间。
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

1. 执行 `hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
