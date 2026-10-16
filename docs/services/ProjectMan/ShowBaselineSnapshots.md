# ShowBaselineSnapshots

根据快照版本查询特性集

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/feature-set/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_version_id
    optional    string    query    特性集快照版本ID，不传则查询当前版本特性集，传值则查询对应版本的特性集
```

## 请求示例

```bash
hcloud ProjectMan ShowBaselineSnapshots --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    消息
  result.[N].id
    string    特性集ID
  result.[N].number
    string    编号
  result.[N].parent_id
    string    父特性集ID
  result.[N].title
    string    标题
  result.[N].position_float
    string    位置信息
  result.[N].created_by.id
    string    用户Id
  result.[N].created_by.name
    string    用户名称
  result.[N].created_by.nick_name
    string    用户昵称
  result.[N].modified_by.id
    string    用户Id
  result.[N].modified_by.name
    string    用户名称
  result.[N].modified_by.nick_name
    string    用户昵称
  result.[N].created_date
    string    **参数解释**：
    特性集创建时间的时间戳。
    **取值范围**：
    不涉及。
  result.[N].modified_date
    string    **参数解释**：
    特性集修改时间的时间戳。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": [
    {
      "child_fs": [
        {
          "child_fs": [
            {
              "child_fs": [
                {
                  "child_fs": null,
                  "created_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "created_date": "1712020264000",
                  "id": "981847412113842176",
                  "modified_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "modified_date": "1712020264000",
                  "number": "FS20240402738983",
                  "parent_id": "981644718250041344",
                  "position_float": 1,
                  "title": "11"
                }
              ],
              "created_by": {
                "id": "a360371833bf4c558f796fd707b44daf",
                "name": "devcloud_devcloud_01",
                "nick_name": "测试账号"
              },
              "created_date": "1711971938000",
              "id": "981644718250041344",
              "modified_by": {
                "id": "a360371833bf4c558f796fd707b44daf",
                "name": "devcloud_devcloud_01",
                "nick_name": "测试账号"
              },
              "modified_date": "1711971938000",
              "number": "FS20240401737949",
              "parent_id": "978983008897904641",
              "position_float": 1,
              "title": "1-1"
            },
            {
              "child_fs": [
                {
                  "child_fs": null,
                  "created_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "created_date": "1711971959000",
                  "id": "981644805718056960",
                  "modified_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "modified_date": "1711971959000",
                  "number": "FS20240401737951",
                  "parent_id": "981644750294523904",
                  "position_float": 1,
                  "title": "1-2-1"
                },
                {
                  "child_fs": null,
                  "created_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "created_date": "1711971985000",
                  "id": "981644911709302785",
                  "modified_by": {
                    "id": "a360371833bf4c558f796fd707b44daf",
                    "name": "devcloud_devcloud_01",
                    "nick_name": "测试账号"
                  },
                  "modified_date": "1711972027000",
                  "number": "FS20240401738018",
                  "parent_id": "981644750294523904",
                  "position_float": 2,
                  "title": "1-2-2"
                }
              ],
              "created_by": {
                "id": "a360371833bf4c558f796fd707b44daf",
                "name": "devcloud_devcloud_01",
                "nick_name": "测试账号"
              },
              "created_date": "1711971946000",
              "id": "981644750294523904",
              "modified_by": {
                "id": "a360371833bf4c558f796fd707b44daf",
                "name": "devcloud_devcloud_01",
                "nick_name": "测试账号"
              },
              "modified_date": "1711971946000",
              "number": "FS20240401737950",
              "parent_id": "978983008897904641",
              "position_float": 2,
              "title": "1-2"
            }
          ],
          "created_by": {
            "id": "a360371833bf4c558f796fd707b44daf",
            "name": "devcloud_devcloud_01",
            "nick_name": "测试账号"
          },
          "created_date": "1711337337000",
          "id": "978983008897904641",
          "modified_by": {
            "id": "a360371833bf4c558f796fd707b44daf",
            "name": "devcloud_devcloud_01",
            "nick_name": "测试账号"
          },
          "modified_date": "1711971830000",
          "number": "FS20240325720621",
          "parent_id": "981644262727655424",
          "position_float": 1,
          "title": "mod1-min-0325-1 特性树"
        }
      ],
      "created_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "devcloud_devcloud_01",
        "nick_name": "测试账号"
      },
      "created_date": "1711971830000",
      "id": "981644262727655424",
      "modified_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "devcloud_devcloud_01",
        "nick_name": "测试账号"
      },
      "modified_date": "1711971830000",
      "number": "FS20240401737948",
      "parent_id": null,
      "position_float": 2,
      "title": "mod1-min-0325-1特性树"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
