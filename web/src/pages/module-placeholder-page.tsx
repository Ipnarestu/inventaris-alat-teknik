import { ArrowLeft, Construction, Layers } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/card'

interface ModulePlaceholderPageProps {
  title: string
  stage: string
  description: string
  plannedFeatures: string[]
}

export function ModulePlaceholderPage({
  title,
  stage,
  description,
  plannedFeatures,
}: ModulePlaceholderPageProps) {
  return (
    <div className="page-stack">
      <Card className="placeholder-card">
        <CardHeader>
          <div className="placeholder-badge-row">
            <Badge variant="primary">
              <Construction size={13} />
              <span>{stage}</span>
            </Badge>
            <Badge variant="neutral">Fondasi Rute SPA Aktif</Badge>
          </div>
          <CardTitle className="placeholder-title">{title}</CardTitle>
          <CardDescription className="placeholder-desc">
            {description}
          </CardDescription>
        </CardHeader>

        <CardContent className="placeholder-content">
          <div className="planned-box">
            <div className="planned-box-title">
              <Layers size={16} />
              <span>Cakupan Implementasi pada Tahap Berikutnya:</span>
            </div>
            <ul className="planned-list">
              {plannedFeatures.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          </div>

          <div className="placeholder-actions">
            <Link to="/" className="link-reset">
              <Button variant="primary">
                <ArrowLeft size={16} />
                <span>Kembali ke Ringkasan Sistem</span>
              </Button>
            </Link>
            <Link to="/diagnostik" className="link-reset">
              <Button variant="outline">
                <span>Lihat Diagnostik Database</span>
              </Button>
            </Link>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
