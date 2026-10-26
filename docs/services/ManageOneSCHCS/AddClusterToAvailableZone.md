# AddClusterToAvailableZone

添加指定集群到可用分区下。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcserviceaccess/clusters`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --available_zone_id
    required    string    query    可用分区ID。
  --cloud_infra_id
    required    string    body    资源池ID。
  --cluster_res_ids.[N]
    required    array<string>    body    未关联AZ的资源集群ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "cluster_res_ids": [
      {}
    ]
  },
  "query": {
    "available_zone_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
