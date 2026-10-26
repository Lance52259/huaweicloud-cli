# ListAvailableZones

查询资源池中的可用分区列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    optional    string    query    云资源池ID。
  --limit
    optional    string    query    分页查询参数，单页数据的个数。
  --name
    optional    string    query    可用分区名称，支持通过可用分区名称进行模糊搜索，可选。
  --start
    optional    string    query    分页查询参数，页数的开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAvailableZones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAvailableZones --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "az_id": "3B2796AB138C3F818902A7755E438382",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az01",
      "status": "normal",
      "type": "FC"
    },
    {
      "az_id": "7E4DB7FEDF46321093CB39CA90CE4AA2",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az02",
      "status": "normal",
      "type": "FC"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
