# DisassociateGeipSegmentInstance

全域弹性公网IP段解绑后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}/disassociate-instance`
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
  --global_eip_segment_id
    required    string    path    全域弹性公网IP段的ID
```

## 请求示例

```bash
hcloud GEIP DisassociateGeipSegmentInstance --cli-profile=profileName --X-Apig-AppCode=value --domain_id=value --global_eip_segment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    本次请求的job id
  global_eip_segment
    string    全域弹性公网IP段信息
  global_eip_segment.id
    string    全域弹性公网IP段的ID
  global_eip_segment.name
    string    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
    "name": "geip-48cc"
  },
  "job_id": "8b79a692-2a37-4508-a7a9-6d33d1028cb3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
