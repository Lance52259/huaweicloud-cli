# ListTaskParameter

任务配置检查参数

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/config-parameters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --check_id
    required    integer    body    **参数解释：**
    参数已废弃，默认填写0即可。
    **约束限制:**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --language
    required    string    body    **参数解释:**
    兼容历史版本的废弃参数，不校验真实性。规则集对应语言，通过[[查询规则集列表](https://support.huaweicloud.com/api-codecheck/ListRulesets.html)](tag:hws)[[查询规则集列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRulesets.html)](tag:hws_hk)[查询规则集列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口可获取到规则集ID对应的语言。
    **约束限制:**
    不涉及。
    **取值范围:**
    与ruleset_id规则集的语言对应。
    **默认取值：**
    不涉及。
  --ruleset_id
    required    string    body    **参数解释:**
    兼容历史版本的废弃参数，不校验真实性。规则集ID，通过[[查询规则集列表](https://support.huaweicloud.com/api-codecheck/ListRulesets.html)](tag:hws)[[查询规则集列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRulesets.html)](tag:hws_hk)[查询规则集列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口可获取到规则集ID。
    **约束限制:**
    不涉及。
    **取值范围:**
    长度为[1~32]个字符。
    **默认取值：**
    不涉及。
  --status
    required    string    body    **参数解释:**
    当前规则集对应的编译配置总开关。
    **约束限制:**
    不涉及。
    **取值范围:**
    - off：关闭。
    - on：打开。
    **默认取值：**
    不涉及。
  --task_check_settings.[N].cfg_key
    optional    string    body    **参数解释:**
    规则集对应的编译配置条件键。
    **约束限制:**
    不涉及。
    **取值范围:**
    - compileTool：编译工具。
    - buildToolVersion：编译工具版本。
    - compileScriptCmd：编译命令。
    **默认取值：**
    不涉及。
  --task_check_settings.[N].cfg_value
    optional    string    body    **参数解释:**
    规则集对应的编译配置值。
    **约束限制:**
    cfg_key为compileTool、buildToolVersion时，cfg_value的值必填。
    **取值范围:**
    - ant1.10.1-jdk1.8: ant镜像。
    - ant1.10.13-jdk1.8: ant镜像。
    - ant1.10.3-jdk1.8: ant镜像。
    - ant1.9.4-jdk1.8: ant镜像。
    - cmake2.8.12-gcc4.8.5: C++镜像。
    - cmake2.8.12-gcc5.5.0: C++镜像。
    - cmake2.8.12-gcc6.4.0: C++镜像。
    - cmake2.8.12-gcc7.3.0: C++镜像。
    - cmake3.10.1-gcc4.8.5: C++镜像。
    - cmake3.10.1-gcc5.5.0: C++镜像。
    - cmake3.10.1-gcc6.4.0: C++镜像。
    - cmake3.10.1-gcc7.3.0: C++镜像。
    - cmake3.15.5-gcc7.5.0: C++镜像。
    - cmake3.15.5-gcc8.3.0: C++镜像。
    - cmake3.16.0-gcc9.2.0: C++镜像。
    - dotnetcore2.2: C#镜像。
    - dotnetcore3.0: C#镜像。
    - dotnetcore3.1: C#镜像。
    - dotnetcore5.0: C#镜像。
    - dotnetcore6.0: C#镜像。
    - dotnetcore7.0: C#镜像。
    - dotnetcore8.0: C#镜像。
    - dotnetcore9.0: C#镜像。
    - go-1.10.3: go镜像。
    - go-1.11.6: go镜像。
    - go-1.12.1: go镜像。
    - go-1.23: go镜像。
    - gradle2.13-jdk1.8: gradle镜像。
    - gradle2.14.1-jdk1.8: gradle镜像。
    - gradle3.3-jdk1.8: gradle镜像。
    - gradle4.1-jdk1.8: gradle镜像。
    - gradle4.2-jdk1.8: gradle镜像。
    - gradle4.3-jdk1.8: gradle镜像。
    - gradle4.4-jdk1.8: gradle镜像。
    - gradle4.5-jdk1.8: gradle镜像。
    - gradle4.6-jdk1.8: gradle镜像。
    - gradle4.7-jdk1.8: gradle镜像。
    - gradle4.8-jdk1.8: gradle镜像。
    - gradle4.8-jdk1.9: gradle镜像。
    - gradle4.9-jdk1.8: gradle镜像。
    - gradle4.9-jdk1.9: gradle镜像。
    - gradlew: gradle镜像。
    - maven3.3.1-jdk7: maven镜像。
    - maven3.5.3-jdk1.10: maven镜像。
    - maven3.5.3-jdk1.11: maven镜像。
    - maven3.5.3-jdk1.7: maven镜像。
    - maven3.5.3-jdk1.8: maven镜像。
    - maven3.5.3-jdk1.9: maven镜像。
    - maven3.5.3-jdk7: maven镜像。
    - maven3.5.3-jdk8-open: maven镜像。
    - maven3.6.1-jdk10: maven镜像。
    - maven3.6.1-jdk9: maven镜像。
    - maven3.6.3-jdk11: maven镜像。
    - maven3.8.5-jdk1.17: maven镜像。
    - maven3.8.5-jdk17: maven镜像。
    - maven3.9.5-jdk21: maven镜像。
    - mono6-msbuild16-dotnetcoresdk2.1: C#镜像。
    - mono6-msbuild16-dotnetcoresdk2.2: C#镜像。
    - mono6-msbuild16-dotnetcoresdk3.0: C#镜像。
    - mono6-msbuild16-dotnetcoresdk3.1: C#镜像。
    - mono6-msbuild16-dotnetcoresdk5.0: C#镜像。
    - mono6-msbuild16-dotnetcoresdk6.0: C#镜像。
    - msbuild15-dotnetframework3.5: C#镜像。
    - msbuild15-dotnetframework4.7.2: C#镜像。
    - msbuild16-dotnetframework4.8: C#镜像。
    **默认取值：**
    不涉及。
  --task_check_settings.[N].status
    optional    string    body    **参数解释:**
    当前检查参数key对应的开启状态，填写"on"即可。
    **约束限制:**
    不涉及。
    **取值范围:**
    "on"。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck ListTaskParameter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ListTaskParameter --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "check_id": 0,
    "language": "csharp",
    "ruleset_id": "b113b9bee57545738bee86ec69f337a6",
    "status": "on",
    "task_check_settings": [
      {
        "cfg_key": "compileTool",
        "cfg_value": "maven",
        "status": "on"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck ListTaskParameter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
