# ShowWelfareAreaInfo

查询月度运营报告福利区公共信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/operational-report/welfare`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-language
    optional    string    header    language
```

## 请求示例

```bash
hcloud HSS ShowWelfareAreaInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hot_info.title
    string    **参数解释**:
    热点事件标题
    **取值范围**:
    字符长度1-256
  hot_info.url_json
    string    **参数解释**:
    热点事件链接，包括中国站，国际站欧洲站，由console根据不同的场景选择跳转
    **取值范围**:
    字符长度0-65535
  version_update_info.title
    string    **参数解释**:
    版本更新标题
    **取值范围**:
    字符长度1-256
  version_update_info.url_json
    string    **参数解释**:
    版本更新链接，包括中国站，国际站欧洲站，由console根据不同的场景选择跳转
    **取值范围**:
    字符长度0-65535
  activities_info.title
    string    **参数解释**:
    活动大促标题
    **取值范围**:
    字符长度1-256
  activities_info.url_json
    string    **参数解释**:
    活动大促链接，包括中国站，国际站欧洲站，由console根据不同的场景选择跳转
    **取值范围**:
    字符长度0-65535
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "activities_info": {
    "title": "开年采购季要来啦！购买HSS更划算",
    "url_json": "{\"intl\": \"https://activity.xxxcloud.com/intl/zh-cn/beginner-discount.html\",\"hw_china\": \"https://activity.huaweicloud.com/Hisec.html\"}"
  },
  "hot_info": {
    "title": "Runc容器逃逸漏洞（CVE-2024-21626）安全风险通告",
    "url_json": "{\"hw_china\": \"https://bbs.xxxcloud.com/blogs/421434\"}"
  },
  "version_update_info": {
    "title": "HSS重磅升级了，围观一下新功能吧！",
    "url_json": "{\"hw_china\": \"https://support.xxxcloud.com/technologyposter-hss2.0/hss_05_0011.html\"}"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
