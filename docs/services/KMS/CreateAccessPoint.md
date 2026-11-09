# CreateAccessPoint

用于创建接入点

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/access-points`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud KMS CreateAccessPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateAccessPoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_point_name": "123",
    "cluster_id": "string",
    "description": "string",
    "identity": "7584dfc9-461b-4f4e-8d2f-6f55052363f4",
    "keyspace_id": "9af20007-2435-4780-a2ee-e381b72d6bb8",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS CreateAccessPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
