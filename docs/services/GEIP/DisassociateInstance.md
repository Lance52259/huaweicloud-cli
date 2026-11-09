# DisassociateInstance

解绑后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips/{{global_eip_id}}/disassociate-instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --is_reserve_gcb
    required    boolean    header    解绑实例后是否保留GCB，false表示解绑实例后会同时删除GCB
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_id
    required    string    path    全域弹性公网IP的ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP DisassociateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP DisassociateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP DisassociateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  global_eip
    string    全域弹性公网IP信息
  global_eip.id
    string    全域弹性公网IP的ID
  global_eip.name
    string    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  job_id
    string    本次请求的job id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eip": {
    "id": "b8b52c82-e9b2-4142-83c4-778b62c304e5",
    "name": "geip-12e6"
  },
  "job_id": "08ed7233-4bb4-4530-bf42-aac7a3b0b719"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
