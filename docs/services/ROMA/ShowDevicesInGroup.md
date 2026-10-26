# ShowDevicesInGroup

查询设备分组内设备

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/device-groups/{{group_id}}/devices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    integer    path    设备分组ID
  --instance_id
    required    string    path    实例ID
  --device_name
    optional    string    query    设备名称
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --product_name
    optional    string    query    产品名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA ShowDevicesInGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ShowDevicesInGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_name": "value",
    "limit": 1,
    "offset": 1,
    "product_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA ShowDevicesInGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].device_id
    integer    设备ID
  items.[N].device_name
    string    设备名称
  items.[N].product_id
    integer    产品ID
  items.[N].product_name
    string    产品名称
  items.[N].status
    integer    设备状态 0-启用 1-禁用
  items.[N].online_status
    integer    是否在线 0-未连接 1-在线 2-离线
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
