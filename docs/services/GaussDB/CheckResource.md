# CheckResource

资源预校验。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/resource-check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --action
    required    string    body    校验类型。
    - createInstance：校验创建实例。
    - createReadonlyNode：校验创建只读节点。
    - resizeFlavor：校验规格变更。
  --resource.availability_zone
    optional    string    body    可用区码。
  --resource.availability_zone_mode
    optional    string    body    可用区类型，单可用区single或多可用区multi。action为createInstance时必填。
  --resource.enterprise_project_id
    optional    string    body    企业项目ID。action为createInstance时必填。
  --resource.flavor_ref
    optional    string    body    规格码。action为createInstance、resizeFlavor时必填。
  --resource.instance_id
    optional    string    body    实例ID。action为createReadonlyNode、resizeFlavor时必填。
  --resource.instance_num
    optional    integer    body    实例数量。action为createInstance时必填。
  --resource.mode
    optional    string    body    实例类型，目前仅支持Cluster。action为createInstance时必填。
  --resource.node_num
    optional    integer    body    节点数量。action为createInstance、createReadonlyNode时必填。
  --resource.subnet_id
    optional    string    body    子网ID。action为createInstance时必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CheckResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "resource": {
      "availability_zone": "value",
      "availability_zone_mode": "value",
      "enterprise_project_id": "value",
      "flavor_ref": "value",
      "instance_id": "value",
      "instance_num": 1,
      "mode": "value",
      "node_num": 1,
      "subnet_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CheckResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
