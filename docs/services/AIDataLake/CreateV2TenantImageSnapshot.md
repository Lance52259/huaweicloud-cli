# CreateV2TenantImageSnapshot

为指定镜像版本创建快照。此接口为异步接口，一个镜像版本最多创建一个快照，创建后状态为Creating，可通过[查询镜像快照列表](ListV2TenantImageSnapshots.xml)获得镜像快照创建结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/images/{{image_id}}/versions/{{version_id}}/image-snapshots`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    **参数解释**：镜像ID。可通过[查询自定义镜像列表]获取镜像ID(ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --version_id
    required    string    path    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：快照名称（用户指定，用于标识快照用途）。
    **约束限制**：不涉及。
    **取值范围**：以小写字母开头，小写字母、数字、中划线（-）组成，小写字母或数字结尾的1到190字符的字符串。
    **默认取值**：不涉及。
  --image_snapshot_size
    optional    integer    body    **参数解释**：快照大小，单位GiB。
    **约束限制**：不涉及。
    **取值范围**：20~400。
    **默认取值**：不传则基于镜像大小的3倍自动估算。
  --reserved_days
    optional    integer    body    **参数解释**：镜像快照保留天数。超过保留天数自动失效，0表示永久保留。
    **约束限制**：不涉及。
    **取值范围**：0~65536天。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_snapshot_size": 1,
    "name": "value",
    "reserved_days": 1
  },
  "path": {
    "image_id": "value",
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
