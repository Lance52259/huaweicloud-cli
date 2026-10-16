# UpdateBatchClustersTags

该接口用于对集群批量添加或删除标签。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/{{resource_type}}/{{cluster_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定批量添加标签的集群ID。
  --resource_type
    required    string    path    资源类型，当前固定值为“css-cluster”，表示是集群类型。
  --action
    required    string    body    操作类型。通过该属性标识当前所需的操作类型。
    
    - create：批量添加标签。
    - delete：批量删除标签。
  --tags.[N].key
    required    string    body    标签名。
  --tags.[N].value
    required    string    body    标签值。
```

## 请求示例

1. 执行 `hcloud CSS UpdateBatchClustersTags/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateBatchClustersTags/v1 --skeleton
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
    "cluster_id": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CSS UpdateBatchClustersTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
