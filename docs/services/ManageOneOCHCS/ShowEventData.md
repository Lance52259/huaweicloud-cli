# ShowEventData

从CES获取主机配置的接口。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/V1.0/{project_id}/event-data"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/event-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim.0
    required    string    query    指标的维度，格式为：dim.0=instance_id,db2f7577-0be3-4369-b5fc-2a84ff47871b。
  --from
    required    integer    query    查询数据起始时间。UNIX时间戳，单位毫秒。
  --namespace
    required    string    query    命名空间,如 SYS.ECS。
  --to
    required    integer    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
  --type
    required    string    query    事件类型，只允许字母、下划线、中划线，字母开头，长度不超过64，如instance_host_info。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowEventData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowEventData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "from": 1,
    "namespace": "value",
    "to": 1,
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datapoints": [
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    },
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
