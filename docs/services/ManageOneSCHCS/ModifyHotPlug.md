# ModifyHotPlug

弹性云服务器cpu，内存热插的启用或关闭。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/flavor-info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --server_id
    required    string    path    弹性云服务器ID。
  --cloud_infra_id
    optional    string    body    云资源池ID。
  --cpu_hot_plug
    optional    integer    body    cpu热插标识，1是启用，0是关闭；cpu热插标识不能和内存热插标识同时设置。
  --mem_hot_plug
    optional    integer    body    内存热插标识，1是启用，0是关闭。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyHotPlug --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyHotPlug --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "cpu_hot_plug": 1,
    "mem_hot_plug": 1
  },
  "path": {
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyHotPlug --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "9525bccd-163c-418d-897d-478d3b86f436"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
