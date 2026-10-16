# UpdateShrinkNodes

该接口可以对集群现有节点中指定节点进行缩容。包周期类型的集群不支持通过api进行指定节点缩容操作。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/node/offline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待缩容的集群ID。
  --shrink_nodes.[N]
    required    array<string>    body    需要缩容的节点ID。
    
    通过[查询集群详情](ShowClusterDetail.xml)获取instances中的id属性。
  --agency_name
    optional    string    body    委托名称，委托给CSS服务，允许CSS调用您的其他云服务。
  --migrate_data
    optional    string    body    是否迁移数据。
    - "true"：迁移数据。
    - "false"：不迁移数据。
```

## 请求示例

1. 执行 `hcloud CSS UpdateShrinkNodes/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateShrinkNodes/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "migrate_data": "value",
    "shrink_nodes": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateShrinkNodes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
