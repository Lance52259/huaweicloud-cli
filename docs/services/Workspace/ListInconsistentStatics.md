# ListInconsistentStatics

该接口用于查询桌面池中差异统计

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/inconsistent-statics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
```

## 请求示例

```bash
hcloud Workspace ListInconsistentStatics --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_id
    integer    统计productID与桌面池套餐ID不一致的桌面数量
  image_id
    integer    统计imageID与桌面池镜像ID不一致的桌面数量
  disk_num
    integer    统计数据盘数量与桌面池配置不一致的桌面数量
  disk_size
    integer    统计磁盘累加容量与桌面池配置不一致的桌面数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_num": 3,
  "disk_size": 4,
  "image_id": 2,
  "product_id": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
