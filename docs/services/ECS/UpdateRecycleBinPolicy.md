# UpdateRecycleBinPolicy

更新回收站策略

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/recycle-bin/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy.recycle_threshold_day
    required    integer    body    创建多久的虚拟机可以进入回收站
  --policy.retention_hour
    required    integer    body    虚拟机进入回收站后多久删除
```

## 请求示例

```bash
hcloud ECS UpdateRecycleBinPolicy --cli-profile=profileName --project_id=value --policy.recycle_threshold_day=1 --policy.retention_hour=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
