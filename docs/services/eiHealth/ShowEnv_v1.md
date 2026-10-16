# ShowEnv

获取系统配置列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/configs`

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
hcloud eiHealth ShowEnv/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dev_user_pool
    boolean    notebook是否使用专属资源池
  has_dev
    boolean    是否集成开发环境
  has_drug
    boolean    是否部署药物虚拟筛选
  has_encryption_button
    boolean    是否显示加密按钮
  deploy_mode
    string    医疗智能体部署模式
  enable_cold_archive
    boolean    是否支持归档类型存储
  public_bucket_path
    string    医疗智能体公共数据桶https路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deploy_mode": "basic",
  "dev_user_pool": false,
  "enable_cold_archive": true,
  "has_dev": false,
  "has_drug": false,
  "has_encryption_button": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
