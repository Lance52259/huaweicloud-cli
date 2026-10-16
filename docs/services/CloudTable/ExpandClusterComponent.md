# ExpandClusterComponent

扩容指定类型的集群节点

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言类型
  --cluster_id
    required    string    path    集群ID
  --component_name
    required    string    body    扩容节点类型：rs,tsdb,lemon
  --node_num
    required    integer    body    扩容节点范围是 [2,10]
```

## 请求示例

1. 执行 `hcloud CloudTable ExpandClusterComponent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudTable ExpandClusterComponent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "component_name": "value",
    "node_num": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CloudTable ExpandClusterComponent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
