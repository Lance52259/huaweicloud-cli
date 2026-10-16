# UpdateGroupResourcePermissions

更新代码组权限矩阵配置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/groups/{{group_id}}/permissions/{{resource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --resource_id
    required    integer    path    **参数解释：**
    资源Id，通过获取代码组权限资源点列表获取的数据中的Id
    **默认取值：**
    不涉及。
  --data.[N].permissions.[N].enabled
    optional    boolean    body    **参数解释：**
    权限点状态
    **取值范围：**
    - true, 开启。
    - false, 关闭。
  --data.[N].permissions.[N].permission_id
    optional    integer    body    **参数解释：**
    权限点id
    **取值范围：**
    不涉及。
  --data.[N].role_id
    optional    string    body    **参数解释：**
    角色id
    **取值范围：**
    不涉及。
  --data.[N].role_name
    optional    string    body    **参数解释：**
    角色名称
    **取值范围：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": [
      {
        "permissions": [
          {
            "enabled": true,
            "permission_id": 1
          }
        ],
        "role_id": "value",
        "role_name": "value"
      }
    ]
  },
  "path": {
    "group_id": 1,
    "resource_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "status": 200
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
