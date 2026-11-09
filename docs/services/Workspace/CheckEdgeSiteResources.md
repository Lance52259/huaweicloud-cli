# CheckEdgeSiteResources

校验边缘站点资源。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/check-edge-site-resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    required    string    body    可用区id。
  --flavor_id
    optional    string    body    规格id。
  --resource_counts
    optional    integer    body    需要的资源数量。
  --volumes.[N].size
    optional    integer    body    磁盘大小，单位GB。
  --volumes.[N].type
    optional    string    body    磁盘类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CheckEdgeSiteResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CheckEdgeSiteResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone_id": "string",
    "flavor_id": "string",
    "resource_counts": 0,
    "volumes": [
      {
        "size": 0,
        "type": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CheckEdgeSiteResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_enough
    integer    配额是否足够1：足够 0 ：不足。
  resource_remainder.[N].type
    string    资源类型。
  resource_remainder.[N].remainder
    integer    剩余数量。
  resource_remainder.[N].need
    integer    所需资源。
  resource_remainder.[N].volume_type
    string    磁盘类型。type为volume_gigabytes时，会返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_enough": 1,
  "resource_remainder": [
    {
      "need": 0,
      "remainder": 0,
      "type": "string",
      "volume_type": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
