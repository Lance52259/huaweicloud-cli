# ListCategoriesTree

获取某空间下资产目录树。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/datamap/categories/workspace/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --workspace_id
    required    string    path    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
```

## 请求示例

```bash
hcloud DataArtsStudio ListCategoriesTree --cli-profile=profileName --project_id=value --instance=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  categories.[N].guid
    string    主题目录guid。
  categories.[N].name
    string    主题目录名称。
  categories.[N].description
    string    主题目录描述信息。
  categories.[N].code
    string    主题目录编码。
  categories.[N].path
    string    主题目录路径。
  categories.[N].alias
    string    主题目录别名。
  categories.[N].level
    string    主题目录级别。
  categories.[N].ordinal
    integer    主题目录排序。
  categories.[N].name_eng
    string    主题目录英文名称。
  categories.[N].qualified_name
    string    主题目录唯一标识名称。
  categories.[N].create_time
    integer    资产创建时间。
  categories.[N].update_time
    integer    资产修改时间。
  categories.[N].business_meaning
    string    业务意义。
  categories.[N].parent_guid
    string    父级目录guid。
  categories.[N].department
    string    主题目录部门。
  categories.[N].data_owner
    string    数据owner所属部门。
  categories.[N].data_steward
    string    数据管家。
  categories.[N].database.[N]
    array<string>    数据库。
  categories.[N].obs_bucket
    string    obs桶。
  categories.[N].obs_encrypt_bucket
    string    obs加密桶。
  categories.[N].workspace.[N]
    array<string>    所属空间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "categories": [
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": "无",
              "children": [],
              "code": "BO000001",
              "create_time": 1740710703609,
              "data_owner": "zt3",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": "无",
              "guid": "5392aab49fb3bc57dfa556f9d676a835",
              "level": "L3",
              "name": "zt3",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/zt1/zt2/BO000001",
              "qualified_name": "zt1.zt2.BO000001@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
              "update_time": 1740710703609,
              "workspace": []
            }
          ],
          "code": "zt2",
          "create_time": 1740710670634,
          "data_owner": "",
          "data_steward": "",
          "database": null,
          "department": "",
          "description": "",
          "guid": "4a20751ad711b17dbd5eb90fccb22e73",
          "level": "L2",
          "name": "zt2",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/zt1/zt2",
          "qualified_name": "zt1.zt2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1740710670634,
          "workspace": []
        }
      ],
      "code": "zt1",
      "create_time": 1740710623649,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "b9202c80841f08278b32c590def70e9b",
      "level": "L1",
      "name": "zt1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 2,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/zt1",
      "qualified_name": "zt1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1740710623649,
      "workspace": []
    },
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": "无",
              "children": [],
              "code": "BO000002",
              "create_time": 1742202731840,
              "data_owner": "azt",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": "无",
              "guid": "c607b80652995d2e49f125a9259e12d5",
              "level": "L3",
              "name": "azt3",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/azt1/azt2/BO000002",
              "qualified_name": "azt1.azt2.BO000002@Business.0833a5737480d53b2f25c010dc1a7b88-workspace              -171abda634d44255961998b067bd2c40",
              "update_time": 1742202731840,
              "workspace": []
            }
          ],
          "code": "azt2",
          "create_time": 1742202722030,
          "data_owner": "",
          "data_steward": null,
          "database": null,
          "department": "",
          "description": "",
          "guid": "a71eaed2926a4d70989aee8e2f46c10c",
          "level": "L2",
          "name": "azt2",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/azt1/azt2",
          "qualified_name": "azt1.azt2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1742202722030,
          "workspace": []
        }
      ],
      "code": "azt1",
      "create_time": 1742202699735,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "be08ce18633486af69f8347dba126a47",
      "level": "L1",
      "name": "azt1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 3,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/azt1",
      "qualified_name": "azt1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1742202699735,
      "workspace": []
    },
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": "无",
              "children": [],
              "code": "BO000000",
              "create_time": 1740560866403,
              "data_owner": "XX",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": "无",
              "guid": "9c49eaa02f963c8172ac55371008ec9c",
              "level": "L3",
              "name": "slf_test111",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/slf_test1/slf_test11/BO000000",
              "qualified_name": "slf_test1.slf_test11.BO000000@Business.0833a5737480d53b2f25c010dc1a7b88-workspace               -171abda634d44255961998b067bd2c40",
              "update_time": 1740560866403,
              "workspace": []
            }
          ],
          "code": "slf_test11",
          "create_time": 1740560859135,
          "data_owner": "",
          "data_steward": "",
          "database": null,
          "department": "",
          "description": "",
          "guid": "bafbdd0c7642490dbee2856b0ca05e28",
          "level": "L2",
          "name": "slf_test11",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/slf_test1/slf_test11",
          "qualified_name": "slf_test1.slf_test11@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1740560859135,
          "workspace": []
        }
      ],
      "code": "slf_test1",
      "create_time": 1740560848281,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "af2c213acc896685dcde6cde74feae7a",
      "level": "L1",
      "name": "slf_test1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 1,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/slf_test1",
      "qualified_name": "slf_test1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1740560848281,
      "workspace": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
