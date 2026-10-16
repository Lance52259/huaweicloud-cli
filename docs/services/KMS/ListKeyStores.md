# ListKeyStores

查询租户专属密钥库列表

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/keystores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10。
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询。
```

## 请求示例

```bash
hcloud KMS ListKeyStores --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    密钥库总数
  keystores.[N].keystore_id
    string    密钥库ID
  keystores.[N].domain_id
    string    用户域ID
  keystores.[N].keystore_alias
    string    密钥库别名
  keystores.[N].keystore_type
    string    密钥库类型
  keystores.[N].hsm_cluster_id
    string    DHSM集群id，要求集群当前未创建专属密钥库
  keystores.[N].cluster_id
    string    集群ID。当类型为DEFAULT时，cluster_id为”0”。当类型为DHSM时，cluster_id为hsm_cluster_id。当类型为CDMS时，默认密码卡集群，集群ID为“1”。自定义密码卡集群，为cdms_cluster_id
  keystores.[N].create_time
    string    密钥库创建时间，UTC时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keystores": [
    {
      "create_time": 1581507580000,
      "domain_id": "b168fe00ff56492495a7d22974df2d0b",
      "hsm_cluster_id": "cluster_id",
      "keystore_alias": "test",
      "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "keystore_type": "typetest"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
