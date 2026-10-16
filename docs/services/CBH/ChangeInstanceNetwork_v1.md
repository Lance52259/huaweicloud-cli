# ChangeInstanceNetwork

修改云堡垒机实例网络。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cbs/{{server_id}}/network/change`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云堡垒机实例ID，使用UUID格式。
  --nics.[N].subnet_id
    required    string    body    子网ID，字母数字下划线连接符组成。
  --security_groups.[N].id
    required    string    body    云堡垒机实例安全组ID，字母数字下划线连接符组成。
  --type
    required    string    body    云堡垒机实例状态，枚举值如下：
    - create  创建
    - renewals  续费
    - change  扩容
  --nics.[N].ip_address
    optional    string    body    IPV4地址。
  --server_id
    optional    string    body    云堡垒机实例ID。云堡垒机实例状态为renewals或change时必传。
```

## 请求示例

1. 执行 `hcloud CBH ChangeInstanceNetwork/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH ChangeInstanceNetwork/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "server_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud CBH ChangeInstanceNetwork/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    boolean    云堡垒机实例网络状态。下面3个正常则正常，有一个不正常，网络状态为失败。
  security_grp_status
    boolean    云堡垒机实例安全组状态。
    - true  正常
    - false 失败
  firewall_status
    boolean    云堡垒机实例防火墙状态。
    - true  正常
    - false 失败
  public_eip_status
    boolean    云堡垒机实例公网IP状态。
    - true  正常
    - false 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_status": false,
  "public_eip_status": true,
  "security_grp_status": true,
  "status": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
