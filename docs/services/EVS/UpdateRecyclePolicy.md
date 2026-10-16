# UpdateRecyclePolicy

更新回收站策略。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/recycle-bin-volumes/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keep_time
    optional    integer    body    **参数解释**
    回收站的云硬盘保存期限（天），云硬盘进入回收站后多少天才会被彻底删除。
    **约束限制**
    不涉及。
    **取值范围**
    1-365
    **默认取值**
    7
  --switch
    optional    boolean    body    **参数解释**
    回收站开关。
    **约束限制**
    不涉及。
    **取值范围**
    - true：表示打开回收站。
    - false：表示关闭回收站。
    **默认取值**
    不涉及。
  --threshold_time
    optional    integer    body    **参数解释**
    回收站门槛时间，云硬盘创建多少天后删除才会放入回收站。
    **约束限制**
    不涉及。
    **取值范围**
    1-1000
    **默认取值**
    7
```

## 请求示例

```bash
hcloud EVS UpdateRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
