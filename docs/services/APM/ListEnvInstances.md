# ListEnvInstances

获取实例信息列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/mainview/get-env-instance-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --env_id
    required    integer    body    环境id。
  --page
    required    integer    body    当前页码。
  --keyword
    optional    string    body    关键字。
  --page_size
    optional    integer    body    每页数据容量。
  --return_count
    optional    boolean    body    是否返回计数结果。
  --status
    optional    integer    body    实例状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM ListEnvInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListEnvInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "env_id": 0,
    "keyword": "string",
    "page": 0,
    "page_size": 0,
    "return_count": true,
    "status": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM ListEnvInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_info_list.[N].instance_id
    integer    实例id。
  instance_info_list.[N].business_name
    string    应用名称。
  instance_info_list.[N].business_id
    integer    应用id。
  instance_info_list.[N].app_name
    string    组件名称。
  instance_info_list.[N].host_name
    string    主机名称。
  instance_info_list.[N].instance_name
    string    实例名称。
  instance_info_list.[N].ip_address
    string    主机ip地址。
  instance_info_list.[N].env_id
    integer    环境ID。
  instance_info_list.[N].agent_version
    string    Javaagent版本。
  instance_info_list.[N].last_heartbeat
    integer    最后心跳时间。
  instance_info_list.[N].register_time
    integer    注册时间。
  instance_info_list.[N].last_modify_user_id
    string    最后修改用户id。
  instance_info_list.[N].instance_status
    integer    实例状态。
  instance_info_list.[N].last_modify_user_name
    string    最后修改用户名称。
  instance_info_list.[N].last_modify_time
    integer    最后修改时间。
  total_count
    integer    实例总数。
  online_count
    integer    在线实例总数。
  offline_count
    integer    离线实例总数。
  disable_count
    integer    停止实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disable_count": 0,
  "instance_info_list": [
    {
      "agent_version": "2.2.8",
      "app_name": null,
      "business_id": null,
      "business_name": null,
      "env_id": null,
      "host_name": "apm2-apm-pu-task-6b5bbfc84d-rxlhr",
      "instance_id": 15,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "172.16.3.39",
      "last_heartbeat": 1666682386000,
      "last_modify_time": 0,
      "last_modify_user_id": null,
      "last_modify_user_name": null,
      "register_time": 1666664387000
    },
    {
      "agent_version": "2.2.8",
      "app_name": null,
      "business_id": null,
      "business_name": null,
      "env_id": null,
      "host_name": "apm2-apm-pu-task-6b5bbfc84d-gtrrs",
      "instance_id": 16,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "172.16.3.7",
      "last_heartbeat": 1666682377000,
      "last_modify_time": 0,
      "last_modify_user_id": null,
      "last_modify_user_name": null,
      "register_time": 1666664436000
    }
  ],
  "offline_count": 0,
  "online_count": 0,
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
