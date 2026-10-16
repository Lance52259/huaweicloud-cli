# ShowRecyclePolicy

查询回收站策略。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/recycle-bin-volumes/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud EVS ShowRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch
    boolean    **参数解释**
    回收站开关。
    **取值范围**
    - true：表示回收站已打开。
    - false：表示回收站已关闭。
  threshold_time
    integer    **参数解释**
    回收站的门槛时间，云硬盘创建多少天后删除才会放入回收站。
    **取值范围**
    1-1000
  keep_time
    integer    **参数解释**
    回收站的云硬盘保存期限（天），云硬盘进入回收站后多少天才会被彻底删除。
    **取值范围**
    1-365
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keep_time": 7,
  "switch": true,
  "threshold_time": 7
}
```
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
