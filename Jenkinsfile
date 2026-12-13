pipeline {
    agent any
    options {
        disableConcurrentBuilds()
        skipDefaultCheckout(true)
        timestamps()
    }
    parameters {
        string(name: 'BRANCH', defaultValue: '', trim: true, description: '留空使用 Jenkins SCM 配置的分支')
        choice(name: 'ENV', choices: ['dev', 'beta', 'prod'], description: '镜像环境和 Vite 构建模式')
        string(name: 'ACCOUNT_URL', defaultValue: '', trim: true, description: '账号平台访问地址，留空使用当前站点主机的 5174 端口')
        string(name: 'GMT_URL', defaultValue: '', trim: true, description: '默认 GMT 访问地址，留空使用当前站点主机的 7100 端口')
        booleanParam(name: 'PUSH_IMAGE', defaultValue: false, description: '归档成功后将三个镜像推送到 Docker Hub')
    }
    environment {
        NAMESPACE = 'xiaoguyun'
        SERVICES = 'platform-server platform-account platform-center'
    }
    stages {
        stage('检出平台代码') {
            steps {
                deleteDir()
                script {
                    if (!(params.ENV in ['dev', 'beta', 'prod'])) {
                        error('不支持的打包环境')
                    }
                    def selectedBranch = params.BRANCH
                    if (params.BRANCH) {
                        def remote = scm.userRemoteConfigs[0]
                        git branch: params.BRANCH, url: remote.url, credentialsId: (remote.credentialsId ?: '')
                    } else {
                        def revision = checkout scm
                        selectedBranch = env.BRANCH_NAME ?: revision.GIT_BRANCH
                    }
                    def branch = selectedBranch ?: sh(script: 'git rev-parse --abbrev-ref HEAD', returnStdout: true).trim()
                    def prefix = branch.replaceFirst('^origin/', '').replaceAll('[^A-Za-z0-9_.-]', '-').replaceAll('^[.-]+', 'b-').take(90)
                    env.BUILD_ENV = params.ENV
                    env.PREFIX = prefix + '-' + params.ENV
                    env.VERSION = env.PREFIX + '-' + sh(script: 'git rev-parse --short=12 HEAD', returnStdout: true).trim()
                }
            }
        }
        stage('构建后端和两个前端') {
            steps {
                sh '''
                    set -eu
                    docker build -t "$NAMESPACE/platform-server:$VERSION" server
                    docker build -t "$NAMESPACE/platform-account:$VERSION" --build-arg APP=account-platform --build-arg BUILD_ENV="$BUILD_ENV" web
                    docker build -t "$NAMESPACE/platform-center:$VERSION" --build-arg APP=project-center --build-arg BUILD_ENV="$BUILD_ENV" --build-arg VITE_ACCOUNT_PLATFORM_URL="$ACCOUNT_URL" --build-arg VITE_GMT_URL="$GMT_URL" web
                '''
            }
        }
        stage('验证并归档全部镜像') {
            steps {
                sh '''
                    set -eu
                    docker run --rm --network none "$NAMESPACE/platform-server:$VERSION" --help >/dev/null
                    for svc in platform-account platform-center; do
                        docker run --rm --network none -e PLATFORM_UPSTREAM=http://127.0.0.1:7000 "$NAMESPACE/$svc:$VERSION" nginx -t
                    done
                    set --
                    for svc in $SERVICES; do
                        set -- "$@" "$NAMESPACE/$svc:$VERSION"
                    done
                    docker save -o "platform-$VERSION.tar" "$@"
                    gzip "platform-$VERSION.tar"
                '''
                archiveArtifacts artifacts: 'platform-*.tar.gz', fingerprint: true
            }
        }
        stage('推送到 Docker Hub') {
            when { expression { params.PUSH_IMAGE } }
            steps {
                withCredentials([usernamePassword(credentialsId: 'dockerhub-xiaoguyun', usernameVariable: 'DH_USER', passwordVariable: 'DH_PASS')]) {
                    sh '''
                        set -eu
                        export DOCKER_CONFIG="$(mktemp -d)"
                        trap 'rm -rf "$DOCKER_CONFIG"' EXIT
                        printf '%s' "$DH_PASS" | docker login -u "$DH_USER" --password-stdin
                        for svc in $SERVICES; do
                            docker push "$NAMESPACE/$svc:$VERSION"
                        done
                        for svc in $SERVICES; do
                            docker tag "$NAMESPACE/$svc:$VERSION" "$NAMESPACE/$svc:$PREFIX-latest"
                            docker push "$NAMESPACE/$svc:$PREFIX-latest"
                        done
                    '''
                }
            }
        }
    }
    post {
        always {
            sh '''
                if [ -n "$VERSION" ]; then
                    for svc in $SERVICES; do
                        docker rmi "$NAMESPACE/$svc:$VERSION" || true
                        if [ "$PUSH_IMAGE" = true ]; then
                            docker rmi "$NAMESPACE/$svc:$PREFIX-latest" || true
                        fi
                    done
                fi
            '''
            deleteDir()
        }
    }
}
