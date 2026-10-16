# CheckResource

资源预校验。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/resource-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GaussDB CheckResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud GaussDB CheckResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    结果。
    - true：表示通过。
    - false：表示不通过。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
