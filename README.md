
# Zero-Admin 电商系统

> 注：ORM持久层已经整体切换成gorm
> 后端接口改动较大,前端正在重新适配中

> 基础代码生成工具

## goctl-helper is out! 🎉🎉🎉
**goland可视化插件，基于database生成api和protobuf文件(用于goctl官方插件使用)**

[goctl-helper](https://plugins.jetbrains.com/plugin/25693-goctl-helper)

## 安装
```shell
go install github.com/feihua/generate-code@latest

generate-code golang zero --dsn "root:123456@tcp(127.0.0.1:3306)/demo" --tableNames sys_ --prefix sys_  --rpcClient sysclient --author liufeihua
```
Zero-Admin 是一套基于 go-zero 框架实现的电商系统，采用 Docker 容器化部署，包含前台商城系统和后台管理系统。


## 前台商城系统

### 模块介绍

1. **首页门户**: 提供用户访问网站的入口，展示热门商品和推荐信息。

2. **商品推荐**: 根据用户的历史行为和个人喜好，推荐个性化商品。

3. **商品搜索**: 强大的商品搜索功能，支持关键字搜索、筛选等。

4. **商品展示**: 以优雅的方式展示商品信息，包括详细描述、价格、评价等。

5. **购物车**: 用户可以将喜欢的商品添加到购物车，方便批量购买。

6. **订单流程**: 提供完整的订单流程，包括下单、支付、发货、收货等环节。

7. **会员中心**: 用户可以管理个人信息、查看订单状态、积分等。

8. **帮助中心**: 提供用户常见问题解答、售后政策等信息。

### 技术栈

- go-zero 框架实现，高性能、易扩展。
- 前端采用现代化的前端框架，例如 React 或 Vue。
- Docker 容器化部署，方便快捷。

## 后台管理系统

### 模块介绍

1. **商品管理**: 管理商品信息，包括添加、编辑、删除商品。

2. **订单管理**: 实时监控订单状态，支持订单发货、取消等操作。

3. **会员管理**: 管理用户信息，包括注册用户、会员等级等。

4. **促销管理**: 管理营销活动，例如满减、打折等。

5. **运营管理**: 管理广告、推广等运营活动。

6. **内容管理**: 管理网站内容，包括公告、资讯等。

7. **权限管理**: 管理系统用户权限，确保安全性。

8. **设置**: 系统配置，包括支付方式、物流信息等。

### 技术栈

- go-zero 框架提供后台接口支持。
- 使用现代化的前端框架进行界面开发。
- 数据库采用 mysql。
- Docker 容器化部署，方便管理和维护。

# 文档地址
[https://feihua.github.io/](https://feihua.github.io/) 正在完善
#
[zero-admin-ui是后台的pc管理端](https://github.com/feihua/zero-admin-ui)是一个基于react实现的管理后台

[flutter_mall是zero-admin的app端](https://github.com/feihua/flutter_mall)是一个Flutter的电商实战项目，包括首页、列表页、详细页、购物车页、会员中心和支付(支付对接的是支付宝)

[zero-pc-web 是 zero-admin 的网页端](https://github.com/feihua/zero-pc-web)zero-pc-web 是一个基于 React 框架实现的 web
端电商系统(预览地址[http://129.204.203.29/pc/](http://129.204.203.29/pc/))



# android版本
android版本体验地址 [flutter-mall-app](https://www.pgyer.com/OoW2Zy)


# 项目模板
[zero-admin-template](https://github.com/feihua/zero-admin-template)(只包含基础的rbac权限)

# 1.项目预览

**预览地址**http://129.204.203.29/mall <span  style="color: red;"> 账号：admin 密码: 123456</span>

**vue版本预览地址**http://129.204.203.29/vue/login <span  style="color: red;"> 账号：admin 密码: 123456</span>

**web端**预览地址[http://129.204.203.29/pc/](http://129.204.203.29/pc/)
> 注：演示账号部分功能修改删除权限未开放。



# 2.感谢
[go-zero](https://github.com/zeromicro/go-zero)
<p></p>

[mall](https://github.com/macrozheng/mall)

## 许可证

本项目采用 Apache License 2.0 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

如果您觉得这个项目对您有帮助，请给我们一个 ⭐️，这将鼓励我们持续改进！



----
# 3. How to run project in local docker env
```shell
docker compose -f docker-compose.full.yml up -d
```



----
# 4. setup git repositoty

Since you cloned `zero-admin` from someone else's repository (`feihua/zero-admin`), checked out the `dev` branch, and now want to continue development as your own project, I recommend using the **Fork + Upstream model**, or a simpler independent-repository model.

For your situation, I recommend the second one: **keep the original repository as&#x20;**`upstream`**, and use your own GitHub repository as&#x20;**`origin`**.**

This is a standard Git workflow for developing your own version of an open-source project.

## **1. Understand your current Git setup**

Your current configuration:

```plaintext
Local project: zero-admin

origin:
https://github.com/feihua/zero-admin.git

Local branches:
dev     3c602909
master  df5dc7b5
```

Your local `dev` branch contains your recent development:

- Docker Compose setup
- File manager service startup
- Kafka and Flink integration
- Order event implementation

You want to publish this development to:

`https://github.com/thatkrisyang/shopping_mall_admin`

The desired configuration:

Your GitHub repository

**thatkrisyang/shopping_mall_admin**

origin — your development destination

git push / git pull

**Your local MacBook**

zero-admin / dev branch

git fetch / git pull

Original GitHub repository

**feihua/zero-admin**

upstream — original source code

## **2. Configure two remote repositories**

Go to your local project:

```bash
cd ~/workspace/zero-admin
```

**Step A: Rename the original&#x20;**`origin`**&#x20;to&#x20;**`upstream`**.**

```bash
git remote rename origin upstream
```

This preserves your connection to the original developer's repository.

**Step B: Add your own GitHub repository as&#x20;**`origin`**.**

```bash
git remote add origin https://github.com/thatkrisyang/shopping_mall_admin.git
```

**Step C: Verify both remotes.**

```bash
git remote -v
```

Expected:

```plaintext
origin    https://github.com/thatkrisyang/shopping_mall_admin.git (fetch)
origin    https://github.com/thatkrisyang/shopping_mall_admin.git (push)

upstream  https://github.com/feihua/zero-admin.git (fetch)
upstream  https://github.com/feihua/zero-admin.git (push)
```

## **3. Push your development to your own repository**

First, check whether your GitHub repository already has a `dev` branch:

```bash
git ls-remote --heads origin
```

If there is no existing `dev` branch, push:

```bash
git push -u origin dev
```

This uploads your current development to:

[shopping_mall_admin – dev branch](https://github.com/thatkrisyang/shopping_mall_admin/tree/dev?utm_source=chatgpt.com)

Your local `dev` branch will now track `origin/dev`.

## **4. Your future development workflow**

This is the important part.

**A. Develop your own features**

```bash
git add .
git commit -m "Add Kafka event processing"
git push
```

**B. Get updates from the original developer**

For example, if the original developer updates their `dev` branch:

```bash
git fetch upstream
```

Review new commits:

```bash
git log upstream/dev --oneline -10
```

If you want to integrate those updates into your own `dev` branch:

```bash
git switch dev
git merge upstream/dev
```

Then push the integrated changes to your GitHub:

```bash
git push
```

Review merge conflicts if any occur before completing the merge.

## **5. Git commands you should remember**

| Command                  | Purpose                                   |
| ------------------------ | ----------------------------------------- |
| `git push`               | Push your code to your GitHub             |
| `git pull`               | Pull changes from your own GitHub         |
| `git fetch upstream`     | Fetch original developer's updates        |
| `git merge upstream/dev` | Integrate original developer's dev branch |
| `git remote -v`          | Check remote repositories                 |
| `git branch -vv`         | Check branch tracking                     |

## **6. My recommended repository structure**

For your second development, I'd keep the following arrangement:

| Item                          | Repository / Branch                |
| ----------------------------- | ---------------------------------- |
| Original source               | `feihua/zero-admin`                |
| Your project                  | `thatkrisyang/shopping_mall_admin` |
| Your development branch       | `dev`                              |
| Your production/stable branch | `main`                             |

Eventually, you can merge tested features from `dev` into `main` when your project is stable.

**One additional recommendation:** Update your own README to explain that this project is based on `feihua/zero-admin`, and document your additions (Docker Compose, Kafka, Flink, etc.). This will make your second-development project easier to maintain and showcase in your SWE portfolio.

**For now, execute these commands in order:**

```bash
git remote rename origin upstream

git remote add origin https://github.com/thatkrisyang/shopping_mall_admin.git

git remote -v

git ls-remote --heads origin

git push -u origin dev
```

Don't use `git push --force`. You want to preserve the original project's history and your own development history.