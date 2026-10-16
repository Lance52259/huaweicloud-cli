# ShowImagePayPerScanStatistics

查询镜像按次扫描统计数据。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/pay-per-scan/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowImagePayPerScanStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  repository_scan_num
    integer    仓库镜像扫描成功次数
  cicd_scan_num
    integer    CICD镜像扫描成功次数
  free_quota_num
    integer    免费扫描次数
  already_given
    boolean    是否赠送过免费次数
  image_free_quota
    integer    登录容器镜像界面赠送的次数
  high_risk.local
    integer    本地镜像
  high_risk.registriy
    integer    仓库镜像（已废弃，请使用registry）
  high_risk.registry
    integer    仓库镜像
  high_risk.cicd
    integer    cicd镜像
  has_risk.local
    integer    本地镜像
  has_risk.registriy
    integer    仓库镜像（已废弃，请使用registry）
  has_risk.registry
    integer    仓库镜像
  has_risk.cicd
    integer    cicd镜像
  total.local
    integer    本地镜像
  total.registriy
    integer    仓库镜像（已废弃，请使用registry）
  total.registry
    integer    仓库镜像
  total.cicd
    integer    cicd镜像
  unscan.local
    integer    本地镜像
  unscan.registriy
    integer    仓库镜像（已废弃，请使用registry）
  unscan.registry
    integer    仓库镜像
  unscan.cicd
    integer    cicd镜像
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "already_given": true,
  "cicd_scan_num": 10,
  "free_quota_num": 2,
  "has_risk": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "high_risk": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "image_free_quota": 10,
  "repository_scan_num": 5,
  "total": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "unscan": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
