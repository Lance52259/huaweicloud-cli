# ListSupabaseApplicationFlavors

查询可用规格，含每个AZ的可售状态和支持版本。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/supabase/flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --az_code
    optional    string    query    -
  --is_free
    optional    boolean    query    -
  --mode
    optional    string    query    -
  --spec_code
    optional    string    query    -
  --version
    optional    string    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListSupabaseApplicationFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSupabaseApplicationFlavors --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "az_code": "value",
    "is_free": true,
    "mode": "value",
    "spec_code": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListSupabaseApplicationFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors
    array    -
  flavors.availability_zones
    array    -
  flavors.availability_zones.code
    string    -
  flavors.availability_zones.status
    string    -
  flavors.group_type
    string    -
  flavors.id
    string    -
  flavors.mode
    string    -
  flavors.ram
    integer    -
  flavors.spec_code
    string    -
  flavors.vcpus
    integer    -
  flavors.version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "availability_zones": [
        {
          "code": "string",
          "status": "string"
        }
      ],
      "group_type": "string",
      "id": "string",
      "mode": "string",
      "ram": 0,
      "spec_code": "string",
      "vcpus": 0,
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
