# RotateNodeCert

该API用于在指定集群下轮转节点证书。作为集群证书轮转操作的补偿机制：当通过配套的集群证书轮转接口执行轮转时，若部分节点证书轮转失败，可通过调用本接口进行重试。
> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/rotate-cert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --apiVersion
    required    string    body    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    required    string    body    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    List
  --nodeList.[N].nodeID
    required    string    body    **参数解释**：
    节点ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE RotateNodeCert/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE RotateNodeCert/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "nodeList": [
      {
        "nodeID": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE RotateNodeCert/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
