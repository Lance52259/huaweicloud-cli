# ListCnInfosBeforeReduce

查询协调节点列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/coordinators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListCnInfosBeforeReduce --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  max_reduction_num
    integer    单次缩容允许最大步长。
  nodes.[N].id
    string    节点ID。
  nodes.[N].name
    string    节点名称。
  nodes.[N].status
    string    节点状态。
    取值：
    值为“normal”，表示节点正常。
    值为“abnormal”，表示节点异常。
    值为“creating”，表示节点正在创建。
    值为“createfail”，表示节点创建失败。
  nodes.[N].availability_zone
    string    可用区。
  nodes.[N].support_reduce
    boolean    是否允许删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "cc6fd964d93f4003851dfc29d57d30a5in14",
  "max_reduction_num": 10,
  "nodes": [
    {
      "availability_zone": "az2",
      "id": "25b7f16ee4084b7884d52f1bdfab4e68no14",
      "name": "UTS-gauss-7362_gaussdbv5cn_0",
      "status": "normal",
      "support_reduce": true
    },
    {
      "availability_zone": "az3",
      "id": "ad6f02f31744422fa8ce487e81c9e7afno14",
      "name": "UTS-gauss-7362_gaussdbv5cn_1",
      "status": "normal",
      "support_reduce": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
