# ShowCIInstance

查询单个CI实例数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/{{class-name}}/{{instance-id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --class-name
    required    string    path    资源类型，和《资源北向模型》中的资源类型保持一致。
  --instance-id
    required    string    path    CI实例ID，与查询指定CI实例数据返回值中的id字段保持一致。
  --contentSelector
    optional    string    query    要返回的字段，默认返回所有字段，如果设置了groupName，则contentSelector为该属性组内的属性，格式：["attr1"，"attr2"]。
  --groupName
    optional    string    query    要返回的属性所属属性组名称，默认不返回属性组属性。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowCIInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCIInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "class-name": "value",
    "instance-id": "value"
  },
  "query": {
    "contentSelector": "value",
    "groupName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "class_Id": 1016,
  "class_Name": "TENANT_DOMAIN",
  "createdDate": "",
  "email": "",
  "enabled": "true",
  "enterpriseName": "",
  "extendInfo": "",
  "id": 192900013699462,
  "last_Modified": 1493373379562,
  "name": "DOMAIN_007008",
  "nativeId": "trend_test12",
  "ownerId": 1125103277044845400,
  "phone": "",
  "regionName": "",
  "resId": 5594342420150366000,
  "serviceNativeId": "",
  "serviceType": "",
  "taskId": 20170422000001904
}
```

## 常见错误码

该云服务暂无内置错误码数据。
