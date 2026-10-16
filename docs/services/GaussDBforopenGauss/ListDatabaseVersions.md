# ListDatabaseVersions

查询数据库引擎的版本。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.2/{{project_id}}/datastore/versions`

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
    optional    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 100]
    **默认取值**:
    100
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为1，limit指定为10，则只展示第2-11条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListDatabaseVersions --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  database_versions.[N].software_version
    string    **参数解释**：
    数据库三位引擎版本。
    **取值范围**：
    不涉及。
  database_versions.[N].hotfixes.[N].version
    string    **参数解释**：
    热补丁版本。
    **取值范围**：
    不涉及。
  database_versions.[N].hotfixes.[N].create_time
    integer    **参数解释**：
    热补丁的创建时间，UNIX时间戳格式，单位是毫秒。
    **取值范围**：
    不涉及。
  database_versions.[N].hotfixes.[N].deploy_modes.[N].default_upgrade
    boolean    **参数解释**：
    补丁默认升级策略。
    **取值范围**：
    - true：无需选择，默认升级该版本。
    - false：用户可选，选择后升级该版本。
  database_versions.[N].hotfixes.[N].deploy_modes.[N].update_time
    integer    **参数解释**：
    热补丁升级策略的修改时间，UNIX时间戳格式，单位是毫秒。
    **取值范围**：
    不涉及。
  database_versions.[N].hotfixes.[N].deploy_modes.[N].mode
    string    **参数解释**：
    可升级该补丁的实例部署形态。
    **取值范围**：
    - distributed：包括独立部署，基础版混合部署。
    - centralization_standard：包括主备版。
  total
    integer    **参数解释**：
    数据库三位引擎版本总个数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_versions": [
    {
      "hotfixes": [
        {
          "create_time": 1652084311000,
          "default_version": true,
          "deploy_modes": [
            {
              "default_upgrade": true,
              "update_time": 1652084311000
            }
          ],
          "version": "3.208.0.1"
        }
      ],
      "software_version": "3.208.0"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
