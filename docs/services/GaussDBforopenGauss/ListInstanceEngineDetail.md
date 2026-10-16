# ListInstanceEngineDetail

查看实例引擎版本分布

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/datastore/instances`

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
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListInstanceEngineDetail --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engine_instance_details.[N].engine_version
    string    引擎版本号。
  engine_instance_details.[N].instances.[N].instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  engine_instance_details.[N].instances.[N].instance_name
    string    实例名称。
  engine_instance_details.[N].instances.[N].status
    string    实例状态。
  engine_instance_details.[N].instances.[N].type
    string    实例类型。
  engine_instance_details.[N].instances.[N].solution
    string    实例部署形态。
  engine_instance_details.[N].instances.[N].hotfix_versions
    string    已升级热补丁版本。
  total_count
    integer    引擎版本数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "engine_instance_details": [
    {
      "engine_version": 8.102
    },
    {
      "instances": [
        {
          "hotfix_versions": "8.102.0.1,8.102.0.2",
          "instance_id": "881208cd129e40e0ae587841e7c6ace1in14",
          "instance_name": "gauss-3c7d",
          "solution": "triset",
          "status": "nomal",
          "type": "centralization_standard"
        },
        {
          "hotfix_versions": "8.102.0.1,8.102.0.2",
          "instance_id": "20ba433bd7ee40da9cf35064f04f9e4cin14",
          "instance_name": "gauss-7875",
          "solution": "hcs2",
          "status": "normal",
          "type": "distributed"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
