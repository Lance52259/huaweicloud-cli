# ShowClusterEncryptInfo

获取集群加密信息。非加密集群不支持该功能，返回信息为空。
**约束限制**：
转加密集群起始支持版本：8.0.0
转加密集群guestAgent起始支持版本：8.3.0.200

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/encrypt-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowClusterEncryptInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    加密ID，仅DWS内部使用。
    **取值范围**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  master_key_id
    string    **参数解释**：
    KMS密钥ID。
    **取值范围**：
    不涉及。
  master_key_name
    string    **参数解释**：
    KMS密钥名称。
    **取值范围**：
    不涉及。
  last_rotate_key_time
    string    **参数解释**：
    最后做密钥轮转的时间。
    **取值范围**：
    不涉及。
  crypt_algorithm
    string    **参数解释**：
    加密方式。
    **取值范围**：
    generalCipher：scc国际加密算法
    SMCompatible：scc国密算法
    SMCompatibleL4：加密卡加密
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "d4562cd3-4f49-4d06-93b4-ec338338cfce",
  "crypt_algorithm": "generalCipher",
  "id": "c6450cd3-4f49-4d06-93b4-ec338338cfce",
  "last_rotate_key_time": "2025-07-02T14:30:00",
  "master_key_id": "d92562ae-d635-4770-99d7-6cedbb1a2854",
  "master_key_name": "kms-01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
