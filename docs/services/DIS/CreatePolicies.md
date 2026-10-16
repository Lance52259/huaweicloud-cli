# CreatePolicies

本接口用于给指定通道添加权限策略。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/streams/{{stream_name}}/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    需要添加授权策略的通道名称。
  --action_type
    required    string    body    授权操作类型。
    
    - putRecords：上传数据。
    - getRecords：下载数据。
  --effect
    required    string    body    授权影响类型。
    
    - accept：允许该授权操作。
  --principal_name
    required    string    body    授权用户。
    
    如果授权给指定租户，格式为：domainName.*；如果授权给租户下的指定子用户，则格式为：domainName.userName；
    
    支持多账号添加，用","隔开，比如：domainName1.userName1,domainName2.userName2；
  --stream_id
    required    string    body    通道唯一标识符。
```

## 请求示例

1. 执行 `hcloud DIS CreatePolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreatePolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_type": "value",
    "effect": "value",
    "principal_name": "value",
    "stream_id": "value"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreatePolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
