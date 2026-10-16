# UpdateGlobalEip

更新全域弹性公网IP信息

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/global-eips/{{global_eip_id}}`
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
  --global_eip_id
    required    string    path    -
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

1. 执行 `hcloud GEIP UpdateGlobalEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP UpdateGlobalEip --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

```bash
hcloud GEIP UpdateGlobalEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
