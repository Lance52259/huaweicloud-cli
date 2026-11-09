# ListFlavors

通过此API获取所用支持的应用资源规格。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/metadata/flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ServiceStage ListFlavors/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].flavor_id
    string    资源规格。
  flavors.[N].storage_size
    string    存储大小。
  flavors.[N].num_cpu
    string    CPU限制。
  flavors.[N].num_cpu_init
    string    CPU初始。
  flavors.[N].memory_size
    string    内存限制。
  flavors.[N].memory_size_init
    string    内存初始。
  flavors.[N].label
    string    展示标签。
  flavors.[N].custom
    boolean    是否是自定义资源规格。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "custom": false,
      "flavor_id": "MICRO-5G:0.5C:1G",
      "label": "Micro: 5G Storage, 0.5 CPU, 1G Memory",
      "memory_size": "1Gi",
      "memory_size_init": "200Mi",
      "num_cpu": "500m",
      "num_cpu_init": "200m",
      "storage_size": "5G"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
