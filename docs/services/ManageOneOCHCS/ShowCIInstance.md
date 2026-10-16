# ShowCIInstance

查询单个CI实例数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/{{class-name}}/{{instance-id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS ShowCIInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCIInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ShowCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
