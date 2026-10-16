# CreateAccessPoint

用于创建接入点

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/access-points`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_point_name
    required    string    body    **参数解释：**
    接入点的名称
    **约束限制：**
    满足正则表达式^[a-zA-Z0-9:/_-]{1,255}$
    **取值范围：**
    1-255
    **默认取值：**
    不涉及
  --keyspace_id
    required    string    body    **参数解释：**
    接入点归属的可信密钥空间ID
    **约束限制：**
    UUID格式，满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    required    integer    body    **参数解释：**
    接入点的类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 1：ECS
    - 2：CCE
    - 3：Custom
    **默认取值：**
    不涉及
  --cluster_id
    optional    string    body    **参数解释：**
    创建CCE接入点时必填，CCE集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    接入点描述信息
    **约束限制：**
    不涉及
    **取值范围：**
    1-255
    **默认取值：**
    不涉及
  --identity
    optional    string    body    **参数解释：**
    接入点的唯一标志
    **约束限制：**
    ECS接入点填入ecs_id
    CCE接入点填入CCE集群公钥信息
    Custom接入点无需填写，创建Custom接入点后，会生成一对密钥对，可以下载私钥，使用私钥签名，服务端验证签名
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud KMS CreateAccessPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateAccessPoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_point_name": "value",
    "cluster_id": "value",
    "description": "value",
    "identity": "value",
    "keyspace_id": "value",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateAccessPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_point_id
    string    **参数解释：**
    创建的接入点ID
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_point_id": "2f272d65-3f86-4b5e-a460-da4e184cb3e5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
