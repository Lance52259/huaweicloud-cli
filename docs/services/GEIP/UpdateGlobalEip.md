# UpdateGlobalEip

更新全域弹性公网IP信息

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/global-eips/{{global_eip_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_id
    required    string    path    全域弹性公网IP的ID
  --dry_run
    optional    boolean    body    -
  --global_eip.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --global_eip.name
    optional    string    body    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP UpdateGlobalEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP UpdateGlobalEip --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP UpdateGlobalEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "global_eip": {
    "id": "dad6a045-c939-456c-92f2-3c41b0750260",
    "name": "geip-981ff"
  },
  "job_id": "a5746ca9-9a3f-4c43-9d83-2f8534422e0b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
