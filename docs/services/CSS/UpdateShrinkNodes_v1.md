# UpdateShrinkNodes

该接口可以对集群现有节点中指定节点进行缩容。包周期类型的集群不支持通过api进行指定节点缩容操作。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/node/offline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpdateShrinkNodes/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateShrinkNodes/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "migrate_data": "string",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpdateShrinkNodes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
