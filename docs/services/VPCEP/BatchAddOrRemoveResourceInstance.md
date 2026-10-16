# BatchAddOrRemoveResourceInstance

为指定Endpoint Service或Endpoint批量添加或删除标签。
 - 一个资源上最多有10个标签。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID，Endpoint Service ID或Endpoint ID。
  --resource_type
    required    string    path    资源类型。
     - endpoint_service：终端节点服务
     - endpoint：终端节点
  --action
    required    string    body    操作标识：仅限于
    create（创建）
    delete（删除）
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    key需要满足标签字符集规范。
  --tags.[N].value
    optional    string    body    值。action为create时必选，每个值最大长度255个unicode字符， 删除时如果value有值按照key/value删除， 如果value没值，则按照key删除。 value需要满足标签字符集规范。
```

## 请求示例

1. 执行 `hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
