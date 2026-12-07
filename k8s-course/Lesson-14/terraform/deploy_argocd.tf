provider "helm" {
  kubernetes = {
    config_path    = "~/.kube/config"
    config_context = "docker-desktop"
  }
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = "docker-desktop"
}

module "argocd_local" {
  source        = "./argocd"
  chart_version = "5.46.2"
}

module "argocd_local_root" {
  source             = "./argocd-root"
  git_source_path    = "demo-dev/applications"
  git_source_repoURL = "git@github.com:amirbabayev/argocd.git"
}