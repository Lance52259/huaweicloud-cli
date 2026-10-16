# UpdateResourceEnterpriseProjectRelation

更新资源和配额单元的关系。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/enterprise_projects/{enterprise_project_id}}/resource
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/resource-lifecycle/v3.0/enterprise_projects/{{enterprise_project_id}}/resource`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --enterprise_project_id
    required    string    path    配额单元ID。
  --resources.[N].action
    optional    string    body    本次要执行的操作类型。
  --resources.[N].cloud_infra_id
    optional    string    body    云资源池ID，1~64位。
  --resources.[N].created_at
    optional    string    body    操作时间
  --resources.[N].region_id
    optional    string    body    区域ID。
  --resources.[N].resource_id
    optional    string    body    资源ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resources": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "created_at": "value",
        "region_id": "value",
        "resource_id": "value"
      }
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failResourceIds": []
}
```

## 常见错误码

该云服务暂无内置错误码数据。
