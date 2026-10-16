# DisassociateGeipSegmentInstance

全域弹性公网IP段解绑后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}/disassociate-instance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eip_segment_id
    required    string    path    -
```

## 请求示例

```bash
hcloud GEIP DisassociateGeipSegmentInstance --cli-profile=profileName --X-Apig-AppCode=value --domain_id=value --global_eip_segment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
