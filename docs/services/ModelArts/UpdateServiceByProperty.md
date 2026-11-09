# UpdateServiceByProperty

更新模型服务的单个属性，目前只支持instance_count(更新模型服务实例数量)，仅运行中、告警、异常状态下的在线服务可以执行该操作。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/services/{{service_id}}/property`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID。
  --changed_property
    required    string    body    属性名称，目前只支持instance_count(更新模型服务实例数量)。
  --configs.[N].changed_value
    optional    string    body    属性值，只支持整数，changed_property属性值为"instance_count"时，该值必须大于或小于当前实例数。
  --configs.[N].model_id
    optional    string    body    模型ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateServiceByProperty --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateServiceByProperty --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "changed_property": "instance_count",
    "configs": [
      {
        "changed_value": 45,
        "model_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af5"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts UpdateServiceByProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_time
    string    本次更新时间，仅触发服务配置升级时会返回，比如修改config参数，可根据此时间从服务更新记录中过滤出此次的更新结果；修改描述或启停服务不会返回此参数。
  resource_ids
    string    更新的资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "update_time": 1712026426703
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.0203",
  "error_msg": "Invalid token."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
